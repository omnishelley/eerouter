// Package gateway implements the OpenAI Chat Completions and Anthropic
// Messages compatible proxy endpoints, including routing, failover, usage
// accounting and cache capture.
package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"eerouter/internal/capture"
	"eerouter/internal/config"
	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/idgen"
	"eerouter/internal/routing"
	"eerouter/internal/store"
)

type Handler struct {
	cfg     *config.Config
	store   *store.Store
	capture *capture.Service
	engine  *routing.Engine
	rt      RuntimeStore
	client  *http.Client
	log     *slog.Logger
}

func NewHandler(cfg *config.Config, st *store.Store, cp *capture.Service, rt RuntimeStore, log *slog.Logger) *Handler {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: time.Duration(cfg.Gateway.ResponseHeaderTimeoutSeconds) * time.Second,
	}
	return &Handler{
		cfg:     cfg,
		store:   st,
		capture: cp,
		engine:  routing.NewEngine(rt),
		rt:      rt,
		client:  &http.Client{Transport: transport},
		log:     log,
	}
}

// Mux returns the gateway endpoints wrapped with permissive CORS for browser clients.
func (h *Handler) Mux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		h.handle(w, r, domain.ProtocolOpenAI)
	})
	mux.HandleFunc("POST /v1/messages", func(w http.ResponseWriter, r *http.Request) {
		h.handle(w, r, domain.ProtocolAnthropic)
	})
	mux.HandleFunc("GET /v1/models", h.handleModels)
	mux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		writeJSONError(w, domain.ProtocolOpenAI, http.StatusNotFound, "not_found", i18n.T(i18n.FromRequest(r), "gw.notFound"))
	})
	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Add("Vary", "Access-Control-Request-Headers")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			reqHeaders := r.Header.Get("Access-Control-Request-Headers")
			if reqHeaders == "" {
				reqHeaders = "Authorization, Content-Type, x-api-key, anthropic-version, anthropic-beta"
			}
			w.Header().Set("Access-Control-Allow-Headers", reqHeaders)
			w.Header().Set("Access-Control-Max-Age", "86400")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-Id, request-id")
		next.ServeHTTP(w, r)
	})
}

func extractAPIKey(r *http.Request, protocol string) string {
	bearer := ""
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		bearer = strings.TrimSpace(auth[7:])
	}
	xKey := strings.TrimSpace(r.Header.Get("x-api-key"))
	if protocol == domain.ProtocolAnthropic {
		if xKey != "" {
			return xKey
		}
		return bearer
	}
	if bearer != "" {
		return bearer
	}
	return xKey
}

func bgCtx(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

const (
	capRequest  = 32 * 1024
	maxErrRunes = 400
)

// proxyOutcome gathers everything needed to write usage and cache records.
type proxyOutcome struct {
	requestID     string
	start         time.Time
	protocol      string
	va            *domain.VirtualAccount
	vm            *domain.VirtualModel
	target        *domain.Target
	upstreamBody  []byte
	status        int
	success       bool
	errMsg        string
	usage         Usage
	respBytes     []byte
	respTruncated bool
	ttftMs        int
	attempts      int
	stream        bool
}

// finalize records usage in MySQL and offers the cache record to Redis. It uses
// background contexts so client disconnects do not lose accounting data.
func (h *Handler) finalize(o proxyOutcome, capSet capture.Settings) {
	latencyMs := int(time.Since(o.start).Milliseconds())
	st := o.start.UTC()
	u := o.usage

	usageRec := &domain.UsageRecord{
		RequestID:          o.requestID,
		VirtualAccountID:   o.va.ID,
		VirtualAccountName: o.va.Name,
		VirtualModelID:     o.vm.ID,
		VirtualModelName:   o.vm.ModelID,
		Protocol:           o.protocol,
		Success:            o.success,
		StatusCode:         o.status,
		PromptTokens:       u.PromptTokens,
		CompletionTokens:   u.CompletionTokens,
		TotalTokens:        u.TotalTokens,
		LatencyMs:          latencyMs,
		TTFTMs:             o.ttftMs,
		AttemptCount:       o.attempts,
		ErrorMessage:       truncateRunes(o.errMsg, maxErrRunes),
		CreatedAt:          st,
	}

	cacheRec := &domain.CacheRecord{
		RequestID:          o.requestID,
		VirtualAccountID:   o.va.ID,
		VirtualAccountName: o.va.Name,
		VirtualModelID:     o.vm.ID,
		VirtualModelName:   o.vm.ModelID,
		Protocol:           o.protocol,
		Stream:             o.stream,
		StatusCode:         o.status,
		Success:            o.success,
		PromptTokens:       u.PromptTokens,
		CompletionTokens:   u.CompletionTokens,
		TotalTokens:        u.TotalTokens,
		LatencyMs:          latencyMs,
		AttemptCount:       o.attempts,
		ErrorMessage:       truncateRunes(o.errMsg, maxErrRunes),
		CreatedAt:          st,
	}
	if o.target != nil {
		usageRec.RealAccountID = o.target.RealAccountID
		usageRec.RealAccountName = o.target.RealAccountName
		usageRec.RealModelID = o.target.RealModelID
		usageRec.RealModelName = o.target.ModelID
		cacheRec.RealAccountID = o.target.RealAccountID
		cacheRec.RealAccountName = o.target.RealAccountName
		cacheRec.RealModelID = o.target.RealModelID
		cacheRec.RealModelName = o.target.ModelID
	}

	if o.target != nil && o.success {
		ctx, cancel := bgCtx(2 * time.Second)
		h.rt.ObserveLatency(ctx, o.target.ID, float64(latencyMs))
		cancel()
	}

	dctx, cancel := bgCtx(5 * time.Second)
	if err := h.store.InsertUsage(dctx, usageRec); err != nil {
		h.log.Error("写入用量记录失败", "error", err, "request_id", o.requestID)
	}
	cancel()

	if h.capture != nil {
		maxBody := capSet.MaxBodyBytes
		if maxBody <= 0 {
			maxBody = capture.DefaultMaxBodyBytes
		}
		if capSet.Enabled && capSet.CaptureRequest && len(o.upstreamBody) > 0 {
			cacheRec.RequestBody, cacheRec.RequestTruncated = truncateUTF8(string(o.upstreamBody), maxBody)
		}
		if capSet.Enabled && capSet.CaptureResponse && len(o.respBytes) > 0 {
			if o.stream {
				// Streaming bytes were already capped while relaying.
				cacheRec.ResponseBody = string(o.respBytes)
				cacheRec.ResponseTruncated = o.respTruncated
			} else {
				cacheRec.ResponseBody, cacheRec.ResponseTruncated = truncateUTF8(string(o.respBytes), maxBody)
			}
		}
		cctx, ccancel := bgCtx(3 * time.Second)
		if err := h.capture.Record(cctx, cacheRec); err != nil {
			h.log.Warn("写入缓存队列失败", "error", err, "request_id", o.requestID)
		}
		ccancel()
	}
}

func (h *Handler) handle(w http.ResponseWriter, r *http.Request, protocol string) {
	start := time.Now()
	requestID := idgen.RequestID()
	locale := i18n.FromRequest(r)
	w.Header().Set("X-Request-Id", requestID)

	apiKey := extractAPIKey(r, protocol)
	if apiKey == "" {
		writeJSONError(w, protocol, http.StatusUnauthorized, "invalid_api_key", i18n.T(locale, "gw.missingApiKey"))
		return
	}
	va, err := h.store.GetVirtualAccountByKey(r.Context(), apiKey)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSONError(w, protocol, http.StatusUnauthorized, "invalid_api_key", i18n.T(locale, "gw.invalidApiKey"))
		} else {
			h.log.Error("查询虚拟账户失败", "error", err)
			writeJSONError(w, protocol, http.StatusInternalServerError, "internal_error", i18n.T(locale, "gw.internal"))
		}
		return
	}
	if !va.Enabled {
		writeJSONError(w, protocol, http.StatusForbidden, "account_disabled", i18n.T(locale, "gw.accountDisabled"))
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.cfg.Gateway.MaxRequestBodyBytes))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeJSONError(w, protocol, http.StatusRequestEntityTooLarge, "request_too_large", i18n.T(locale, "gw.requestTooLarge"))
		} else {
			writeJSONError(w, protocol, http.StatusBadRequest, "invalid_request", i18n.T(locale, "gw.readBodyFailed", err.Error()))
		}
		return
	}
	info, err := parseRequest(body)
	if err != nil {
		writeJSONError(w, protocol, http.StatusBadRequest, "invalid_request", i18n.Translate(locale, err))
		return
	}

	vm, err := h.store.GetVirtualModelByAccountAndModel(r.Context(), va.ID, info.model)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSONError(w, protocol, http.StatusNotFound, "model_not_found", i18n.T(locale, "gw.modelNotFound", info.model, va.Name))
		} else {
			h.log.Error("查询虚拟模型失败", "error", err)
			writeJSONError(w, protocol, http.StatusInternalServerError, "internal_error", i18n.T(locale, "gw.internal"))
		}
		return
	}
	if !vm.Enabled {
		writeJSONError(w, protocol, http.StatusForbidden, "model_disabled", i18n.T(locale, "gw.modelDisabled", vm.ModelID))
		return
	}

	capSet := capture.Settings{}
	if h.capture != nil {
		capSet = h.capture.Settings()
	}

	targets, err := h.store.ListTargets(r.Context(), vm.ID)
	if err != nil {
		h.log.Error("查询模型映射失败", "error", err)
		writeJSONError(w, protocol, http.StatusInternalServerError, "internal_error", i18n.T(locale, "gw.internal"))
		return
	}
	rc := ExtractContext(protocol, info.top, vm.ModelID, r.Header)
	order, err := h.engine.Order(r.Context(), vm, targets, rc, protocol, false)
	if err != nil {
		msg := i18n.T(locale, "gw.noMapping", vm.ModelID, protocol)
		if !errors.Is(err, routing.ErrNoCandidates) {
			h.log.Error("路由计算失败", "error", err)
			msg = i18n.T(locale, "gw.routeFailed", i18n.Translate(locale, err))
		}
		writeJSONError(w, protocol, http.StatusServiceUnavailable, "no_available_upstream", msg)
		h.finalize(proxyOutcome{requestID: requestID, start: start, protocol: protocol, va: va, vm: vm, status: http.StatusServiceUnavailable, errMsg: msg}, capSet)
		return
	}

	// Prefer candidates that are not cooling down; if all are, try them all anyway.
	live := order.Candidates
	ids := make([]int64, len(live))
	for i := range live {
		ids[i] = live[i].ID
	}
	if cooling := h.rt.InCooldown(r.Context(), ids); len(cooling) > 0 {
		filtered := make([]domain.Target, 0, len(live))
		for _, t := range live {
			if !cooling[t.ID] {
				filtered = append(filtered, t)
			}
		}
		if len(filtered) > 0 {
			live = filtered
		}
	}

	streamCap := 0
	if capSet.Enabled && capSet.CaptureResponse && capSet.MaxBodyBytes > 0 {
		streamCap = capSet.MaxBodyBytes
	}

	var (
		finalTarget       *domain.Target
		finalUpstreamBody []byte
		finalStatus       int
		finalSuccess      bool
		finalErrMsg       string
		finalUsage        Usage
		finalRespBytes    []byte
		finalRespTrunc    bool
		finalTTFT         int
		finalStream       bool
		attempts          int
		committed         bool

		lastRespStatus int
		lastRespBody   []byte
		lastRespHeader http.Header
		lastTarget     *domain.Target
		lastUpBody     []byte
		lastErr        error
	)

	for i := range live {
		t := &live[i]
		attempts++
		upBody, rerr := rewriteBody(info, protocol, t.ModelID)
		if rerr != nil {
			lastErr = rerr
			continue
		}
		upCtx := r.Context()
		cancel := func() {}
		if !info.stream {
			upCtx, cancel = context.WithTimeout(r.Context(), time.Duration(h.cfg.Gateway.UpstreamTimeoutSeconds)*time.Second)
		}
		resp, err := h.sendUpstream(upCtx, r, t, protocol, upBody, requestID)
		if err != nil {
			cancel()
			cctx, ccancel := bgCtx(2 * time.Second)
			h.rt.SetCooldown(cctx, t.ID)
			ccancel()
			lastErr = err
			lastUpBody = upBody
			h.log.Warn("上游请求失败，尝试故障转移", "target_id", t.ID, "error", err)
			continue
		}

		isStream := info.stream && !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "json")

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if !isStream {
				respBody, readErr := io.ReadAll(resp.Body)
				resp.Body.Close()
				cancel()
				if readErr != nil {
					cctx, ccancel := bgCtx(2 * time.Second)
					h.rt.SetCooldown(cctx, t.ID)
					ccancel()
					lastErr = i18n.E("gw.readBodyFailed", readErr)
					lastUpBody = upBody
					h.log.Warn("读取上游响应失败，尝试故障转移", "target_id", t.ID, "error", readErr)
					continue
				}
				copyResponseHeaders(w.Header(), resp.Header)
				w.Header().Set("X-Request-Id", requestID)
				w.WriteHeader(resp.StatusCode)
				_, _ = w.Write(respBody)
				finalTarget = t
				finalUpstreamBody = upBody
				finalStatus = resp.StatusCode
				finalSuccess = true
				finalUsage = FinalizeUsage(protocol, respBody, rc.Tokens)
				finalRespBytes = respBody
				committed = true
				break
			}

			copyResponseHeaders(w.Header(), resp.Header)
			w.Header().Set("X-Request-Id", requestID)
			w.WriteHeader(resp.StatusCode)
			rr := h.relayStream(w, resp, protocol, rc.Tokens, streamCap, start, r.Context())
			resp.Body.Close()
			cancel()
			finalTarget = t
			finalUpstreamBody = upBody
			finalStatus = resp.StatusCode
			finalStream = true
			finalUsage = rr.Usage
			finalRespBytes = rr.Captured
			finalRespTrunc = rr.Truncated
			finalTTFT = rr.TTFTMs
			switch {
			case rr.ClientErr != nil:
				finalSuccess = true
				finalErrMsg = i18n.T(locale, "gw.clientDisconnected")
			case rr.UpstreamErr != nil:
				finalSuccess = false
				finalErrMsg = i18n.T(locale, "gw.upstreamStreamInterrupted", i18n.Translate(locale, rr.UpstreamErr))
				cctx, ccancel := bgCtx(2 * time.Second)
				h.rt.SetCooldown(cctx, t.ID)
				ccancel()
			default:
				finalSuccess = true
			}
			committed = true
			break
		}

		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, h.cfg.Gateway.MaxUpstreamErrorBytes+1))
		resp.Body.Close()
		cancel()
		if int64(len(errBody)) > h.cfg.Gateway.MaxUpstreamErrorBytes {
			errBody = errBody[:h.cfg.Gateway.MaxUpstreamErrorBytes]
		}

		if isFailoverStatus(resp.StatusCode) {
			cctx, ccancel := bgCtx(2 * time.Second)
			h.rt.SetCooldown(cctx, t.ID)
			ccancel()
			lastRespStatus = resp.StatusCode
			lastRespBody = errBody
			lastRespHeader = resp.Header.Clone()
			lastTarget = t
			lastUpBody = upBody
			lastErr = i18n.E("gw.upstreamHttp", resp.StatusCode, upstreamErrorMessage(errBody, resp.StatusCode))
			h.log.Warn("上游返回可重试错误，尝试故障转移", "target_id", t.ID, "status", resp.StatusCode)
			continue
		}

		// Non-retryable upstream error: pass it through unchanged.
		copyResponseHeaders(w.Header(), resp.Header)
		w.Header().Set("X-Request-Id", requestID)
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(errBody)
		finalTarget = t
		finalUpstreamBody = upBody
		finalStatus = resp.StatusCode
		finalSuccess = false
		finalErrMsg = upstreamErrorMessage(errBody, resp.StatusCode)
		finalRespBytes = errBody
		committed = true
		break
	}

	if !committed {
		if lastRespStatus > 0 && lastTarget != nil {
			copyResponseHeaders(w.Header(), lastRespHeader)
			w.Header().Set("X-Request-Id", requestID)
			w.WriteHeader(lastRespStatus)
			_, _ = w.Write(lastRespBody)
			finalTarget = lastTarget
			finalUpstreamBody = lastUpBody
			finalStatus = lastRespStatus
			finalSuccess = false
			finalErrMsg = upstreamErrorMessage(lastRespBody, lastRespStatus)
			finalRespBytes = lastRespBody
		} else {
			msg := i18n.T(locale, "gw.allFailed")
			if lastErr != nil {
				msg += ": " + i18n.Translate(locale, lastErr)
			}
			writeJSONError(w, protocol, http.StatusBadGateway, "upstream_error", msg)
			finalUpstreamBody = lastUpBody
			finalStatus = http.StatusBadGateway
			finalSuccess = false
			finalErrMsg = msg
		}
	}

	h.finalize(proxyOutcome{
		requestID:     requestID,
		start:         start,
		protocol:      protocol,
		va:            va,
		vm:            vm,
		target:        finalTarget,
		upstreamBody:  finalUpstreamBody,
		status:        finalStatus,
		success:       finalSuccess,
		errMsg:        finalErrMsg,
		usage:         finalUsage,
		respBytes:     finalRespBytes,
		respTruncated: finalRespTrunc,
		ttftMs:        finalTTFT,
		attempts:      attempts,
		stream:        finalStream,
	}, capSet)
}

// UpstreamURL resolves the real endpoint for a mapping. OpenAI BaseURL is used
// as-is with /chat/completions appended; Anthropic BaseURL gets /v1/messages
// appended (or just /messages when the BaseURL already ends with /v1).
func UpstreamURL(t domain.Target, protocol string) (string, error) {
	switch protocol {
	case domain.ProtocolOpenAI:
		base := strings.TrimRight(strings.TrimSpace(t.OpenAIBaseURL), "/")
		if base == "" {
			return "", i18n.E("gw.realOpenAIMissing")
		}
		return base + "/chat/completions", nil
	case domain.ProtocolAnthropic:
		base := strings.TrimRight(strings.TrimSpace(t.AnthropicBaseURL), "/")
		if base == "" {
			return "", i18n.E("gw.realAnthropicMissing")
		}
		if strings.HasSuffix(base, "/v1") {
			return base + "/messages", nil
		}
		return base + "/v1/messages", nil
	}
	return "", i18n.E("gw.unsupportedProtocol", protocol)
}

var skipRequestHeaders = map[string]bool{
	"host": true, "connection": true, "keep-alive": true, "proxy-connection": true,
	"proxy-authenticate": true, "proxy-authorization": true, "te": true, "trailer": true,
	"trailers": true, "transfer-encoding": true, "upgrade": true, "content-length": true,
	"accept-encoding": true, "authorization": true, "x-api-key": true, "cookie": true,
}

var skipResponseHeaders = map[string]bool{
	"connection": true, "keep-alive": true, "proxy-connection": true, "proxy-authenticate": true,
	"proxy-authorization": true, "te": true, "trailer": true, "trailers": true,
	"transfer-encoding": true, "upgrade": true, "content-length": true, "content-encoding": true,
	"set-cookie": true, "date": true,
}

func copyResponseHeaders(dst, src http.Header) {
	for k, vals := range src {
		if skipResponseHeaders[strings.ToLower(k)] {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}

func (h *Handler) sendUpstream(ctx context.Context, clientReq *http.Request, t *domain.Target, protocol string, body []byte, requestID string) (*http.Response, error) {
	targetURL, err := UpstreamURL(*t, protocol)
	if err != nil {
		return nil, err
	}
	if clientReq.URL.RawQuery != "" {
		if strings.Contains(targetURL, "?") {
			targetURL += "&" + clientReq.URL.RawQuery
		} else {
			targetURL += "?" + clientReq.URL.RawQuery
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	for k, vals := range clientReq.Header {
		if skipRequestHeaders[strings.ToLower(k)] {
			continue
		}
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-Id", requestID)
	if protocol == domain.ProtocolAnthropic {
		req.Header.Del("Authorization")
		req.Header.Set("x-api-key", t.RealAccountAPIKey)
		if req.Header.Get("anthropic-version") == "" {
			req.Header.Set("anthropic-version", h.cfg.Gateway.DefaultAnthropicVersion)
		}
	} else {
		req.Header.Del("x-api-key")
		req.Header.Del("anthropic-version")
		req.Header.Del("anthropic-beta")
		req.Header.Set("Authorization", "Bearer "+t.RealAccountAPIKey)
	}
	return h.client.Do(req)
}

type relayResult struct {
	Usage       Usage
	TTFTMs      int
	Captured    []byte
	Truncated   bool
	UpstreamErr error
	ClientErr   error
}

func (h *Handler) relayStream(w http.ResponseWriter, resp *http.Response, protocol string, estPrompt, maxCapture int, start time.Time, reqCtx context.Context) relayResult {
	res := relayResult{}
	parser := NewStreamUsageParser(protocol, estPrompt)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, capRequest)
	firstChunk := true
	var readErr error
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if firstChunk {
				res.TTFTMs = int(time.Since(start).Milliseconds())
				firstChunk = false
			}
			parser.Feed(chunk)
			if maxCapture > 0 {
				remain := maxCapture - len(res.Captured)
				if remain > 0 {
					if len(chunk) <= remain {
						res.Captured = append(res.Captured, chunk...)
					} else {
						res.Captured = append(res.Captured, chunk[:remain]...)
						res.Truncated = true
					}
				} else {
					res.Truncated = true
				}
			}
			if _, werr := w.Write(chunk); werr != nil {
				res.ClientErr = werr
				break
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				readErr = err
			}
			break
		}
	}
	res.Usage = parser.Result()
	if res.ClientErr == nil && readErr != nil {
		// A read error caused by the client going away is not an upstream failure.
		if reqCtx.Err() != nil {
			res.ClientErr = reqCtx.Err()
		} else {
			res.UpstreamErr = readErr
		}
	}
	return res
}

func (h *Handler) handleModels(w http.ResponseWriter, r *http.Request) {
	locale := i18n.FromRequest(r)
	key := extractAPIKey(r, domain.ProtocolOpenAI)
	if key == "" {
		writeJSONError(w, domain.ProtocolOpenAI, http.StatusUnauthorized, "invalid_api_key", i18n.T(locale, "gw.missingApiKeyShort"))
		return
	}
	va, err := h.store.GetVirtualAccountByKey(r.Context(), key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSONError(w, domain.ProtocolOpenAI, http.StatusUnauthorized, "invalid_api_key", i18n.T(locale, "gw.invalidApiKey"))
		} else {
			writeJSONError(w, domain.ProtocolOpenAI, http.StatusInternalServerError, "internal_error", i18n.T(locale, "gw.internal"))
		}
		return
	}
	if !va.Enabled {
		writeJSONError(w, domain.ProtocolOpenAI, http.StatusForbidden, "account_disabled", i18n.T(locale, "gw.accountDisabled"))
		return
	}
	models, err := h.store.ListEnabledVirtualModelsByAccount(r.Context(), va.ID)
	if err != nil {
		h.log.Error("查询虚拟模型列表失败", "error", err)
		writeJSONError(w, domain.ProtocolOpenAI, http.StatusInternalServerError, "internal_error", i18n.T(locale, "gw.internal"))
		return
	}
	data := make([]map[string]any, 0, len(models))
	for _, m := range models {
		data = append(data, map[string]any{
			"id":                m.ModelID,
			"object":            "model",
			"created":           m.CreatedAt.Unix(),
			"owned_by":          "eerouter",
			"context_window":    m.ContextWindow,
			"max_output_tokens": m.MaxOutputTokens,
		})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
}
