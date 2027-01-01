// Package integration exercises the real HTTP stack against MySQL, Redis and
// mock OpenAI/Anthropic upstream servers. It requires the services configured
// in config.yaml to be reachable; it uses a separate database (eerouter_it)
// and a unique Redis key prefix so it never touches application data.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"eerouter/internal/api"
	"eerouter/internal/capture"
	"eerouter/internal/config"
	"eerouter/internal/database"
	"eerouter/internal/domain"
	"eerouter/internal/gateway"
	"eerouter/internal/store"
)

type mockReq struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

type mockServer struct {
	srv  *httptest.Server
	mu   sync.Mutex
	reqs []mockReq
	fn   func(http.ResponseWriter, *http.Request, []byte)
}

func newMock(fn func(http.ResponseWriter, *http.Request, []byte)) *mockServer {
	m := &mockServer{fn: fn}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		m.reqs = append(m.reqs, mockReq{Method: r.Method, Path: r.URL.Path, Header: r.Header.Clone(), Body: body})
		m.mu.Unlock()
		m.fn(w, r, body)
	}))
	return m
}

func (m *mockServer) requests() []mockReq {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]mockReq, len(m.reqs))
	copy(out, m.reqs)
	return out
}

func (m *mockServer) last() mockReq {
	reqs := m.requests()
	if len(reqs) == 0 {
		return mockReq{}
	}
	return reqs[len(reqs)-1]
}

func (m *mockServer) count() int { return len(m.requests()) }

func badUpstream(w http.ResponseWriter, r *http.Request, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(`{"error":{"message":"boom from bad upstream","type":"server_error"}}`))
}

func goodUpstream(w http.ResponseWriter, r *http.Request, body []byte) {
	var top map[string]json.RawMessage
	_ = json.Unmarshal(body, &top)
	var model string
	_ = json.Unmarshal(top["model"], &model)
	var stream bool
	_ = json.Unmarshal(top["stream"], &stream)

	if model == "real-400" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"upstream says bad parameter","type":"invalid_request_error"}}`))
		return
	}
	switch r.URL.Path {
	case "/v1/chat/completions":
		if !stream {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Upstream", "good")
			_, _ = w.Write([]byte(`{"id":"chatcmpl-1","object":"chat.completion","model":"real-ok","choices":[{"index":0,"message":{"role":"assistant","content":"from good"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":5,"total_tokens":17}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		fl := w.(http.Flusher)
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-s\",\"choices\":[{\"delta\":{\"role\":\"assistant\",\"content\":\"streamed \"}}]}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-s\",\"choices\":[{\"delta\":{\"content\":\"answer\"}}]}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-s\",\"choices\":[],\"usage\":{\"prompt_tokens\":30,\"completion_tokens\":9,\"total_tokens\":39}}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		fl.Flush()
	case "/v1/messages":
		if !stream {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"real-ok","content":[{"type":"text","text":"anthropic ok"}],"stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":8,"cache_read_input_tokens":5}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		_, _ = fmt.Fprint(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":11,\"cache_read_input_tokens\":4,\"output_tokens\":1}}}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"流式回复\"}}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":7}}\n\n")
		fl.Flush()
		_, _ = fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
		fl.Flush()
	default:
		http.NotFound(w, r)
	}
}

type testEnv struct {
	t        *testing.T
	base     string
	client   *http.Client
	rdb      *redis.Client
	prefix   string
	mockBad  *mockServer
	mockGood *mockServer
}

func (e *testEnv) call(method, path string, body any, headers map[string]string) (int, http.Header, []byte) {
	e.t.Helper()
	var rdr io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rdr = strings.NewReader(b)
		case []byte:
			rdr = bytes.NewReader(b)
		default:
			raw, err := json.Marshal(body)
			if err != nil {
				e.t.Fatalf("marshal body: %v", err)
			}
			rdr = bytes.NewReader(raw)
		}
	}
	req, err := http.NewRequest(method, e.base+path, rdr)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Clone(), data
}

func (e *testEnv) api(method, path string, body any) (int, []byte) {
	e.t.Helper()
	status, _, data := e.call(method, path, body, nil)
	return status, data
}

func (e *testEnv) mustAPI(method, path string, body any, want int, out any) []byte {
	e.t.Helper()
	status, data := e.api(method, path, body)
	if status != want {
		e.t.Fatalf("%s %s: status %d, want %d, body=%s", method, path, status, want, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			e.t.Fatalf("%s %s: decode %T: %v (body=%s)", method, path, out, err, data)
		}
	}
	return data
}

func decodeInto[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("decode %T: %v (body=%s)", v, err, data)
	}
	return v
}

func TestEndToEndGatewayAndAdmin(t *testing.T) {
	cfgPath := "../../../config.yaml"
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	cfg.MySQL.Database = "eerouter_it"
	cfg.Redis.KeyPrefix = fmt.Sprintf("eerouter_it:%d:", time.Now().UnixNano())
	cfg.Server.PublicBaseURL = "auto"
	cfg.Gateway.CooldownSeconds = 30

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.MySQL)
	if err != nil {
		t.Fatalf("open mysql (requires %s:%d): %v", cfg.MySQL.Host, cfg.MySQL.Port, err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatalf("get connection: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}
	for _, table := range []string{"virtual_model_targets", "virtual_models", "real_models", "real_accounts", "virtual_accounts", "usage_records", "cache_records", "settings"} {
		if _, err := conn.ExecContext(ctx, "TRUNCATE TABLE "+table); err != nil {
			conn.Close()
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
	if _, err := conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS=1"); err != nil {
		conn.Close()
		t.Fatalf("re-enable fk checks: %v", err)
	}
	conn.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("connect redis: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	st := store.New(db)
	capSvc := capture.NewService(st, rdb, cfg.Redis.KeyPrefix, logger)
	capCtx, stopCap := context.WithCancel(context.Background())
	defer stopCap()
	capSvc.Start(capCtx)

	rt := gateway.NewRuntime(rdb, cfg.Redis.KeyPrefix, cfg.Gateway.LatencyEWMAAlpha, time.Duration(cfg.Gateway.CooldownSeconds)*time.Second)
	gw := gateway.NewHandler(cfg, st, capSvc, rt, logger)
	admin := api.NewServer(cfg, st, capSvc, api.NewRedisSessionStore(rdb, cfg.Redis.KeyPrefix), logger)

	badMock := newMock(badUpstream)
	defer badMock.srv.Close()
	goodMock := newMock(goodUpstream)
	defer goodMock.srv.Close()

	root := http.NewServeMux()
	root.Handle("/api/", admin.Handler())
	root.Handle("/v1/", gw.Mux())
	ts := httptest.NewServer(root)
	defer ts.Close()

	jar, _ := cookiejar.New(nil)
	env := &testEnv{t: t, base: ts.URL, client: &http.Client{Jar: jar, Timeout: 20 * time.Second}, rdb: rdb, prefix: cfg.Redis.KeyPrefix, mockBad: badMock, mockGood: goodMock}

	// --- auth ---
	if status, _ := env.api("GET", "/api/virtual-accounts", nil); status != 401 {
		t.Fatalf("unauthenticated admin API status = %d, want 401", status)
	}
	if status, _ := env.api("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "wrong"}); status != 401 {
		t.Fatalf("wrong password status = %d, want 401", status)
	}
	env.mustAPI("POST", "/api/auth/login", map[string]string{"username": cfg.Admin.Username, "password": cfg.Admin.Password}, 200, nil)
	me := decodeInto[map[string]any](t, env.mustAPI("GET", "/api/auth/me", nil, 200, nil))
	if me["username"] != cfg.Admin.Username {
		t.Fatalf("me = %v", me)
	}
	info := decodeInto[map[string]any](t, env.mustAPI("GET", "/api/system/info", nil, 200, nil))
	if !strings.HasSuffix(info["openai_base_url"].(string), "/v1") || strings.HasSuffix(info["anthropic_base_url"].(string), "/v1") {
		t.Fatalf("unexpected base urls: %v", info)
	}

	// --- real accounts and models ---
	var badAcct, goodAcct domain.RealAccount
	env.mustAPI("POST", "/api/real-accounts", map[string]any{
		"name": "bad-upstream", "api_key": "sk-bad-secret", "openai_base_url": badMock.srv.URL + "/v1",
		"openai_enabled": true, "anthropic_base_url": "", "anthropic_enabled": false, "enabled": true,
	}, 201, &badAcct)
	env.mustAPI("POST", "/api/real-accounts", map[string]any{
		"name": "good-upstream", "api_key": "sk-good-secret", "openai_base_url": goodMock.srv.URL + "/v1/",
		"openai_enabled": true, "anthropic_base_url": goodMock.srv.URL, "anthropic_enabled": true, "enabled": true,
	}, 201, &goodAcct)
	if strings.HasSuffix(goodAcct.OpenAIBaseURL, "/") {
		t.Errorf("base url should be normalized without trailing slash: %q", goodAcct.OpenAIBaseURL)
	}
	// Invalid account: no protocol enabled.
	if status, _ := env.api("POST", "/api/real-accounts", map[string]any{
		"name": "invalid", "api_key": "k", "openai_enabled": false, "anthropic_enabled": false,
	}); status != 400 {
		t.Errorf("account without protocol status = %d, want 400", status)
	}
	// Duplicate account name.
	if status, _ := env.api("POST", "/api/real-accounts", map[string]any{
		"name": "good-upstream", "api_key": "k", "openai_base_url": "https://x.example/v1", "openai_enabled": true, "anthropic_enabled": false,
	}); status != 409 {
		t.Errorf("duplicate account status = %d, want 409", status)
	}

	var failModel, okModel, bad400Model domain.RealModel
	env.mustAPI("POST", "/api/real-models", map[string]any{"real_account_id": badAcct.ID, "model_id": "real-fail"}, 201, &failModel)
	env.mustAPI("POST", "/api/real-models", map[string]any{"real_account_id": goodAcct.ID, "model_id": "real-ok"}, 201, &okModel)
	env.mustAPI("POST", "/api/real-models", map[string]any{"real_account_id": goodAcct.ID, "model_id": "real-400", "context_window": 200000, "max_output_tokens": 32768}, 201, &bad400Model)
	if failModel.ContextWindow != 1000000 || failModel.MaxOutputTokens != 128000 {
		t.Errorf("default limits not applied: %+v", failModel)
	}
	if bad400Model.ContextWindow != 200000 || bad400Model.MaxOutputTokens != 32768 {
		t.Errorf("custom limits not stored: %+v", bad400Model)
	}
	// Validation: Chinese model id rejected, output > context rejected, duplicate model id.
	if status, _ := env.api("POST", "/api/real-models", map[string]any{"real_account_id": goodAcct.ID, "model_id": "中文模型"}); status != 400 {
		t.Errorf("Chinese model id status = %d, want 400", status)
	}
	if status, _ := env.api("POST", "/api/real-models", map[string]any{"real_account_id": goodAcct.ID, "model_id": "too-big", "context_window": 1000, "max_output_tokens": 2000}); status != 400 {
		t.Errorf("max_output > context status = %d, want 400", status)
	}
	if status, _ := env.api("POST", "/api/real-models", map[string]any{"real_account_id": goodAcct.ID, "model_id": "real-ok"}); status != 409 {
		t.Errorf("duplicate real model status = %d, want 409", status)
	}

	// --- virtual account/model/targets ---
	gen := decodeInto[map[string]string](t, env.mustAPI("GET", "/api/virtual-accounts/generate-key", nil, 200, nil))
	if !domain.ValidAPIKey(gen["api_key"]) {
		t.Fatalf("generated key invalid: %+v", gen)
	}
	var va domain.VirtualAccount
	env.mustAPI("POST", "/api/virtual-accounts", map[string]any{"name": "team-alpha", "description": "测试团队"}, 201, &va)
	if !domain.ValidAPIKey(va.APIKey) || len(va.APIKey) != 35 {
		t.Fatalf("auto-generated key invalid: %q", va.APIKey)
	}
	if status, _ := env.api("POST", "/api/virtual-accounts", map[string]any{"name": "bad-key", "api_key": "sk-123"}); status != 400 {
		t.Errorf("invalid api key status = %d, want 400", status)
	}
	var vm domain.VirtualModel
	env.mustAPI("POST", "/api/virtual-models", map[string]any{"virtual_account_id": va.ID, "model_id": "smart-chat"}, 201, &vm)
	if vm.ContextWindow != 1000000 || vm.MaxOutputTokens != 128000 || vm.RoutingStrategy != "priority" || !vm.RuleFallback {
		t.Errorf("virtual model defaults wrong: %+v", vm)
	}
	if status, _ := env.api("POST", "/api/virtual-models", map[string]any{"virtual_account_id": va.ID, "model_id": "中文模型"}); status != 400 {
		t.Errorf("Chinese virtual model id status = %d, want 400", status)
	}

	var added struct {
		Items []domain.Target `json:"items"`
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/targets", vm.ID), map[string]any{"real_model_ids": []int64{failModel.ID, okModel.ID}, "priority": 100}, 201, &added)
	if len(added.Items) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(added.Items))
	}
	// Give the failing mapping a better (lower) priority so it is tried first.
	var failTarget, okTarget domain.Target
	for _, tg := range added.Items {
		switch tg.RealModelID {
		case failModel.ID:
			failTarget = tg
		case okModel.ID:
			okTarget = tg
		}
	}
	env.mustAPI("PUT", fmt.Sprintf("/api/targets/%d", failTarget.ID), map[string]any{"priority": 10}, 200, &failTarget)
	if failTarget.Priority != 10 || failTarget.Weight != 1 || !failTarget.Enabled {
		t.Errorf("target update wrong: %+v", failTarget)
	}
	// Targets must never leak upstream credentials.
	rawTargets := env.mustAPI("GET", fmt.Sprintf("/api/virtual-models/%d", vm.ID), nil, 200, nil)
	if strings.Contains(string(rawTargets), "sk-good-secret") || strings.Contains(string(rawTargets), "sk-bad-secret") {
		t.Fatalf("upstream API keys leaked in virtual model detail: %s", rawTargets)
	}

	// Route preview: OpenAI puts failing mapping first, Anthropic excludes it.
	var preview struct {
		Candidates []domain.Target  `json:"candidates"`
		Skipped    []map[string]any `json:"skipped"`
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/route-preview", vm.ID), map[string]any{"protocol": "openai", "tokens": 1000}, 200, &preview)
	if len(preview.Candidates) != 2 || preview.Candidates[0].ID != failTarget.ID || preview.Candidates[1].ID != okTarget.ID {
		t.Fatalf("openai preview order wrong: %+v", preview)
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/route-preview", vm.ID), map[string]any{"protocol": "anthropic", "tokens": 1000}, 200, &preview)
	if len(preview.Candidates) != 1 || preview.Candidates[0].ID != okTarget.ID || len(preview.Skipped) != 1 {
		t.Fatalf("anthropic preview wrong: %+v", preview)
	}

	// --- OpenAI non-stream request: failover from bad to good ---
	authOpenAI := map[string]string{"Authorization": "Bearer " + va.APIKey}
	status, hdr, body := env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "smart-chat", "messages": []map[string]string{{"role": "user", "content": "hello"}},
	}, authOpenAI)
	if status != 200 {
		t.Fatalf("openai proxy status = %d, body=%s", status, body)
	}
	reqID := hdr.Get("X-Request-Id")
	if reqID == "" || !strings.Contains(string(body), "from good") || hdr.Get("X-Upstream") != "good" {
		t.Fatalf("unexpected proxy response: id=%q hdr=%v body=%s", reqID, hdr, body)
	}
	if badMock.count() != 1 || goodMock.count() != 1 {
		t.Fatalf("upstream call counts bad=%d good=%d", badMock.count(), goodMock.count())
	}
	badReq, goodReq := badMock.last(), goodMock.last()
	if badReq.Path != "/v1/chat/completions" || badReq.Header.Get("Authorization") != "Bearer sk-bad-secret" || !strings.Contains(string(badReq.Body), `"model":"real-fail"`) {
		t.Errorf("bad upstream request wrong: path=%s auth=%s body=%s", badReq.Path, badReq.Header.Get("Authorization"), badReq.Body)
	}
	if goodReq.Path != "/v1/chat/completions" || goodReq.Header.Get("Authorization") != "Bearer sk-good-secret" || goodReq.Header.Get("X-Request-Id") != reqID || !strings.Contains(string(goodReq.Body), `"model":"real-ok"`) {
		t.Errorf("good upstream request wrong: path=%s auth=%s id=%s body=%s", goodReq.Path, goodReq.Header.Get("Authorization"), goodReq.Header.Get("X-Request-Id"), goodReq.Body)
	}
	if strings.Contains(string(goodReq.Body), "ee-") {
		t.Errorf("virtual key leaked upstream: %s", goodReq.Body)
	}

	// Second request skips the cooling-down mapping.
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "smart-chat", "messages": []map[string]string{{"role": "user", "content": "hello again"}},
	}, authOpenAI)
	if status != 200 {
		t.Fatalf("second openai proxy status = %d body=%s", status, body)
	}
	if badMock.count() != 1 || goodMock.count() != 2 {
		t.Fatalf("cooldown should skip bad mapping: bad=%d good=%d", badMock.count(), goodMock.count())
	}

	// --- stats after two OpenAI requests ---
	type usageResp struct {
		Items  []store.BreakdownRow `json:"items"`
		Totals store.BreakdownRow   `json:"totals"`
	}
	vmUsage := decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=virtual_model", nil, 200, nil))
	if len(vmUsage.Items) != 1 || vmUsage.Items[0].EntityName != "smart-chat" || vmUsage.Items[0].Requests != 2 ||
		vmUsage.Items[0].PromptTokens != 24 || vmUsage.Items[0].CompletionTokens != 10 || vmUsage.Items[0].TotalTokens != 34 ||
		vmUsage.Items[0].ParentName != "team-alpha" {
		t.Fatalf("virtual model usage wrong: %+v", vmUsage.Items)
	}
	rmUsage := decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=real_model", nil, 200, nil))
	if len(rmUsage.Items) != 1 || rmUsage.Items[0].EntityName != "real-ok" || rmUsage.Items[0].TotalTokens != 34 {
		t.Fatalf("real model usage wrong: %+v", rmUsage.Items)
	}
	raUsage := decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=real_account", nil, 200, nil))
	if len(raUsage.Items) != 1 || raUsage.Items[0].EntityName != "good-upstream" || raUsage.Items[0].Requests != 2 {
		t.Fatalf("real account usage wrong: %+v", raUsage.Items)
	}
	// Real account list must report model_count and total_tokens (regression guard).
	raList := decodeInto[struct {
		Items []domain.RealAccount `json:"items"`
	}](t, env.mustAPI("GET", "/api/real-accounts?q=good-upstream", nil, 200, nil))
	if len(raList.Items) != 1 || raList.Items[0].ModelCount != 2 || raList.Items[0].TotalTokens != 34 {
		t.Fatalf("real account list counts wrong: %+v", raList.Items)
	}

	// --- cache capture: Redis list, detail, manual flush, MySQL list ---
	type cacheList struct {
		Items        []domain.CacheRecordMeta `json:"items"`
		Total        int64                    `json:"total"`
		PendingCount int64                    `json:"pending_count"`
	}
	cl := decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=all", nil, 200, nil))
	if cl.Total != 2 || len(cl.Items) != 2 || cl.Items[0].Source != "redis" || cl.PendingCount != 2 {
		t.Fatalf("pending cache list wrong: %+v", cl)
	}
	if cl.Items[0].Source != "redis" || !cl.Items[0].HasRequestBody || !cl.Items[0].HasResponseBody || cl.Items[0].Success != true {
		t.Errorf("pending cache meta wrong: %+v", cl.Items[0])
	}
	// List payload never carries bodies.
	rawList := env.mustAPI("GET", "/api/cache/records?source=all", nil, 200, nil)
	if strings.Contains(string(rawList), "from good") || strings.Contains(string(rawList), `"request_body":`) {
		t.Errorf("cache list should omit bodies: %s", rawList)
	}
	var pendingDetail domain.CacheRecord
	env.mustAPI("GET", "/api/cache/records/"+cl.Items[0].ID, nil, 200, &pendingDetail)
	if pendingDetail.Source != "redis" || !strings.Contains(pendingDetail.RequestBody, `"model":"real-ok"`) || !strings.Contains(pendingDetail.ResponseBody, "from good") {
		t.Fatalf("pending detail wrong: %+v", pendingDetail)
	}
	var flushResp struct {
		Flushed      int   `json:"flushed"`
		PendingCount int64 `json:"pending_count"`
	}
	env.mustAPI("POST", "/api/cache/flush", nil, 200, &flushResp)
	if flushResp.Flushed != 2 || flushResp.PendingCount != 0 {
		t.Fatalf("flush response wrong: %+v", flushResp)
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=all", nil, 200, nil))
	if cl.Total != 2 || cl.Items[0].Source != "mysql" || cl.PendingCount != 0 {
		t.Fatalf("mysql cache list wrong: %+v", cl)
	}
	var dbDetail domain.CacheRecord
	env.mustAPI("GET", "/api/cache/records/"+cl.Items[0].ID, nil, 200, &dbDetail)
	if dbDetail.Source != "mysql" || dbDetail.RequestBody != pendingDetail.RequestBody || dbDetail.ResponseBody != pendingDetail.ResponseBody {
		t.Fatalf("mysql detail mismatch: %+v", dbDetail)
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=redis", nil, 200, nil))
	if cl.Total != 0 || len(cl.Items) != 0 {
		t.Fatalf("redis source should be empty after flush: %+v", cl)
	}
	// 404 for unknown cache id.
	if status, _ := env.api("GET", "/api/cache/records/00000000-0000-4000-8000-000000000000", nil); status != 404 {
		t.Errorf("unknown cache detail status = %d, want 404", status)
	}

	// --- capture settings filter: keyword and token thresholds ---
	type capSettings = capture.Settings
	cur := decodeInto[capSettings](t, env.mustAPI("GET", "/api/cache/settings", nil, 200, nil))
	if !cur.Enabled || cur.TTLSeconds != 86400 || cur.RetentionDays != 30 {
		t.Fatalf("default capture settings wrong: %+v", cur)
	}
	if status, _ := env.api("PUT", "/api/cache/settings", map[string]any{"enabled": true, "ttl_seconds": 5}); status != 400 {
		t.Errorf("invalid capture TTL status = %d, want 400", status)
	}
	cur.FlushIntervalSeconds = 3600
	cur.Keyword = "你好"
	env.mustAPI("PUT", "/api/cache/settings", cur, 200, nil)
	// Request without keyword is not captured (but still counted in stats).
	status, _, _ = env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "smart-chat", "messages": []map[string]string{{"role": "user", "content": "no keyword here"}},
	}, authOpenAI)
	if status != 200 {
		t.Fatalf("filtered request failed: %d", status)
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=all", nil, 200, nil))
	if cl.Total != 2 || cl.PendingCount != 0 {
		t.Fatalf("keyword filter should block capture: %+v", cl)
	}
	// Anthropic request matching the keyword is captured (and tests Anthropic non-stream path).
	authAnthropic := map[string]string{"x-api-key": va.APIKey, "anthropic-version": "2023-06-01"}
	status, hdrA, bodyA := env.call("POST", "/v1/messages", map[string]any{
		"model": "smart-chat", "max_tokens": 100, "messages": []map[string]any{{"role": "user", "content": "你好，帮我总结"}},
	}, authAnthropic)
	if status != 200 || !strings.Contains(string(bodyA), "anthropic ok") {
		t.Fatalf("anthropic proxy status=%d body=%s", status, bodyA)
	}
	if hdrA.Get("Content-Type") != "application/json" {
		t.Errorf("anthropic content-type = %q", hdrA.Get("Content-Type"))
	}
	anthReq := goodMock.last()
	if anthReq.Path != "/v1/messages" || anthReq.Header.Get("x-api-key") != "sk-good-secret" || anthReq.Header.Get("Authorization") != "" ||
		anthReq.Header.Get("anthropic-version") != "2023-06-01" || !strings.Contains(string(anthReq.Body), `"model":"real-ok"`) {
		t.Errorf("anthropic upstream request wrong: path=%s xkey=%s auth=%q version=%s body=%s", anthReq.Path, anthReq.Header.Get("x-api-key"), anthReq.Header.Get("Authorization"), anthReq.Header.Get("anthropic-version"), anthReq.Body)
	}
	if badMock.count() != 1 {
		t.Errorf("anthropic request must not hit openai-only bad mapping: %d", badMock.count())
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=redis", nil, 200, nil))
	if cl.Total != 1 || cl.Items[0].Protocol != "anthropic" || cl.Items[0].TotalTokens != 33 {
		t.Fatalf("keyword-captured anthropic record wrong: %+v", cl)
	}
	vma := decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=virtual_model", nil, 200, nil))
	if vma.Items[0].Requests != 4 || vma.Items[0].PromptTokens != 12*3+25 || vma.Items[0].CompletionTokens != 5*3+8 || vma.Items[0].TotalTokens != 17*3+33 {
		t.Fatalf("usage after anthropic request wrong: %+v", vma.Items[0])
	}
	// Anthropic cache detail body has anthropic response.
	env.mustAPI("GET", "/api/cache/records/"+cl.Items[0].ID, nil, 200, &pendingDetail)
	if pendingDetail.Source != "redis" || !strings.Contains(pendingDetail.ResponseBody, "anthropic ok") || pendingDetail.TotalTokens != 33 {
		t.Fatalf("anthropic cache detail wrong: %+v", pendingDetail)
	}
	env.mustAPI("POST", "/api/cache/flush", nil, 200, nil)

	// --- streaming OpenAI with capture enabled, keyword cleared ---
	cur.Keyword = ""
	cur.CaptureRequest = true
	cur.CaptureResponse = true
	env.mustAPI("PUT", "/api/cache/settings", cur, 200, nil)
	status, hdrS, bodyS := env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "smart-chat", "stream": true, "messages": []map[string]string{{"role": "user", "content": "stream please"}},
	}, authOpenAI)
	if status != 200 {
		t.Fatalf("stream proxy status=%d body=%s", status, bodyS)
	}
	if !strings.Contains(hdrS.Get("Content-Type"), "text/event-stream") || !strings.Contains(string(bodyS), "streamed ") || !strings.Contains(string(bodyS), "[DONE]") {
		t.Fatalf("stream response wrong: ct=%q body=%s", hdrS.Get("Content-Type"), bodyS)
	}
	streamReq := goodMock.last()
	if !strings.Contains(string(streamReq.Body), `"include_usage":true`) || !strings.Contains(string(streamReq.Body), `"model":"real-ok"`) {
		t.Errorf("stream upstream body wrong: %s", streamReq.Body)
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=redis", nil, 200, nil))
	if cl.Total != 1 || !cl.Items[0].Stream || cl.Items[0].PromptTokens != 30 || cl.Items[0].CompletionTokens != 9 || cl.Items[0].TotalTokens != 39 {
		t.Fatalf("streaming cache meta wrong: %+v", cl)
	}
	env.mustAPI("GET", "/api/cache/records/"+cl.Items[0].ID, nil, 200, &pendingDetail)
	if !strings.Contains(pendingDetail.RequestBody, `"include_usage":true`) || !strings.Contains(pendingDetail.ResponseBody, "data: [DONE]") || !pendingDetail.Stream {
		t.Fatalf("streaming cache detail wrong: %+v", pendingDetail)
	}

	// --- streaming Anthropic ---
	status, _, bodyA = env.call("POST", "/v1/messages", map[string]any{
		"model": "smart-chat", "max_tokens": 100, "stream": true, "messages": []map[string]any{{"role": "user", "content": "stream anthropic"}},
	}, authAnthropic)
	if status != 200 || !strings.Contains(string(bodyA), "message_start") || !strings.Contains(string(bodyA), "流式回复") || !strings.Contains(string(bodyA), "message_stop") {
		t.Fatalf("anthropic stream proxy status=%d body=%s", status, bodyA)
	}
	streamAnth := goodMock.last()
	if strings.Contains(string(streamAnth.Body), "include_usage") {
		t.Errorf("anthropic request must not include stream_options: %s", streamAnth.Body)
	}
	cl = decodeInto[cacheList](t, env.mustAPI("GET", "/api/cache/records?source=redis", nil, 200, nil))
	if cl.Total != 2 || cl.Items[0].Protocol != "anthropic" || !cl.Items[0].Stream || cl.Items[0].TotalTokens != 22 {
		t.Fatalf("anthropic streaming cache meta wrong: %+v", cl)
	}
	// Totals: 34 (2 openai) + 17 (filtered) + 33 (anthropic) + 39 (openai stream) + 22 (anthropic stream) = 145
	vma = decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=virtual_model", nil, 200, nil))
	if vma.Items[0].Requests != 6 || vma.Items[0].TotalTokens != 145 || vma.Items[0].Errors != 0 {
		t.Fatalf("usage after streaming wrong: %+v", vma.Items[0])
	}

	// --- non-retryable upstream 400 passthrough & failure accounting ---
	var errVM domain.VirtualModel
	env.mustAPI("POST", "/api/virtual-models", map[string]any{"virtual_account_id": va.ID, "model_id": "error-model"}, 201, &errVM)
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/targets", errVM.ID), map[string]any{"real_model_id": bad400Model.ID}, 201, nil)
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "error-model", "messages": []map[string]string{{"role": "user", "content": "hi"}},
	}, authOpenAI)
	if status != 400 || !strings.Contains(string(body), "upstream says bad parameter") {
		t.Fatalf("400 passthrough wrong: status=%d body=%s", status, body)
	}
	vmUsage = decodeInto[usageResp](t, env.mustAPI("GET", "/api/stats/usage?dimension=virtual_model&q=error-model", nil, 200, nil))
	if len(vmUsage.Items) != 1 || vmUsage.Items[0].Requests != 1 || vmUsage.Items[0].Errors != 1 || vmUsage.Items[0].SuccessRate != 0 {
		t.Fatalf("error usage accounting wrong: %+v", vmUsage.Items)
	}

	// --- custom rules through the API + preview ---
	// Resolve target IDs freshly (rules reference mapping IDs).
	detail := decodeInto[struct {
		Model   domain.VirtualModel `json:"model"`
		Targets []domain.Target     `json:"targets"`
	}](t, env.mustAPI("GET", fmt.Sprintf("/api/virtual-models/%d", vm.ID), nil, 200, nil))
	var goodTargetID int64
	for _, tg := range detail.Targets {
		if tg.RealModelID == okModel.ID {
			goodTargetID = tg.ID
		}
	}
	// Invalid rule expression is rejected.
	if status, _ := env.api("PUT", fmt.Sprintf("/api/virtual-models/%d", vm.ID), map[string]any{
		"routing_mode": "rules", "routing_strategy": "priority",
		"routing_rules": []map[string]any{{"name": "bad", "condition": "tokens >", "targets": []int64{goodTargetID}, "enabled": true}},
	}); status != 400 {
		t.Errorf("invalid rule condition status = %d, want 400", status)
	}
	// Rule referencing a foreign target is rejected.
	if status, _ := env.api("PUT", fmt.Sprintf("/api/virtual-models/%d", vm.ID), map[string]any{
		"routing_mode": "rules", "routing_strategy": "priority",
		"routing_rules": []map[string]any{{"name": "foreign", "condition": "tokens > 10", "targets": []int64{999999}, "enabled": true}},
	}); status != 400 {
		t.Errorf("foreign rule target status = %d, want 400", status)
	}
	// Routing-only update (no model_id / description fields) keeps basic info.
	env.mustAPI("PUT", fmt.Sprintf("/api/virtual-models/%d", vm.ID), map[string]any{
		"routing_mode": "rules", "routing_strategy": "priority", "rule_fallback": true,
		"routing_rules": []map[string]any{
			{"id": "long-ctx", "name": "长上下文", "condition": "tokens > 100000", "targets": []int64{goodTargetID}, "enabled": true},
			{"id": "header-fast", "name": "强制走 good", "condition": "header(\"x-route\") == \"good\" or protocol == \"anthropic\"", "targets": []int64{goodTargetID}, "enabled": true},
		},
	}, 200, nil)
	detail = decodeInto[struct {
		Model   domain.VirtualModel `json:"model"`
		Targets []domain.Target     `json:"targets"`
	}](t, env.mustAPI("GET", fmt.Sprintf("/api/virtual-models/%d", vm.ID), nil, 200, nil))
	if detail.Model.Description != "" || detail.Model.ModelID != "smart-chat" || len(detail.Model.RoutingRules) != 2 || detail.Model.RoutingRules[0].ID != "long-ctx" {
		t.Fatalf("routing update damaged model or rules: %+v", detail.Model)
	}
	var rprev struct {
		MatchedRuleID string           `json:"matched_rule_id"`
		Candidates    []domain.Target  `json:"candidates"`
		Skipped       []map[string]any `json:"skipped"`
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/route-preview", vm.ID), map[string]any{"protocol": "openai", "tokens": 200000}, 200, &rprev)
	if rprev.MatchedRuleID != "long-ctx" || len(rprev.Candidates) != 2 || rprev.Candidates[0].ID != goodTargetID {
		t.Fatalf("rule preview long context wrong: %+v", rprev)
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/route-preview", vm.ID), map[string]any{"protocol": "openai", "tokens": 10, "headers": map[string]string{"x-route": "good"}}, 200, &rprev)
	if rprev.MatchedRuleID != "header-fast" || len(rprev.Candidates) != 2 || rprev.Candidates[0].ID != goodTargetID {
		t.Fatalf("rule preview header wrong: %+v", rprev)
	}
	// The list endpoint includes routing rules so the console can show rule counts.
	vmList := decodeInto[struct {
		Items []domain.VirtualModel `json:"items"`
	}](t, env.mustAPI("GET", "/api/virtual-models?q=smart-chat", nil, 200, nil))
	if len(vmList.Items) != 1 || len(vmList.Items[0].RoutingRules) != 2 {
		t.Fatalf("virtual model list missing routing rules: %+v", vmList.Items)
	}
	// Actually call the gateway with the header rule; target order is good even though bad maps better priority.
	// Clear the cooldown key first so a non-matching request would really hit bad again.
	_ = rdb.Del(context.Background(), fmt.Sprintf("%scooldown:%d", cfg.Redis.KeyPrefix, failTarget.ID)).Err()
	beforeBad, beforeGood := badMock.count(), goodMock.count()
	ruleHeaders := map[string]string{"Authorization": "Bearer " + va.APIKey, "X-Route": "good"}
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{
		"model": "smart-chat", "messages": []map[string]string{{"role": "user", "content": "rule test"}},
	}, ruleHeaders)
	if status != 200 || !strings.Contains(string(body), "from good") {
		t.Fatalf("rule-routed request failed: status=%d body=%s", status, body)
	}
	if badMock.count() != beforeBad || goodMock.count() != beforeGood+1 {
		t.Fatalf("header rule did not route to good first: bad=%d->%d good=%d->%d", beforeBad, badMock.count(), beforeGood, goodMock.count())
	}

	// --- overview ---
	overview := decodeInto[map[string]any](t, env.mustAPI("GET", "/api/stats/overview?days=7", nil, 200, nil))
	summary := overview["summary"].(map[string]any)
	if summary["requests"].(float64) != 8 || summary["total_tokens"].(float64) != 162 || summary["errors"].(float64) != 1 {
		t.Fatalf("overview summary wrong: %+v", summary)
	}
	if len(overview["trend"].([]any)) != 7 {
		t.Errorf("trend should have 7 points")
	}
	if len(overview["top_virtual_models"].([]any)) == 0 || len(overview["recent"].([]any)) == 0 {
		t.Errorf("overview breakdowns missing")
	}
	if status, _ := env.api("GET", "/api/stats/overview?days=0", nil); status != 400 {
		t.Errorf("overview days=0 status = %d, want 400", status)
	}
	if status, _ := env.api("GET", "/api/stats/usage?dimension=bogus", nil); status != 400 {
		t.Errorf("usage invalid dimension status = %d, want 400", status)
	}

	// --- gateway error shapes and auth ---
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{"model": "smart-chat", "messages": []any{}}, nil)
	var oaErr struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &oaErr)
	if status != 401 || oaErr.Error.Code != "invalid_api_key" {
		t.Errorf("openai missing key wrong: %d %s", status, body)
	}
	status, _, body = env.call("POST", "/v1/messages", map[string]any{"model": "smart-chat", "max_tokens": 10, "messages": []any{}}, nil)
	var anErr struct {
		Type  string `json:"type"`
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &anErr)
	if status != 401 || anErr.Type != "error" || anErr.Error.Type != "authentication_error" {
		t.Errorf("anthropic missing key wrong: %d %s", status, body)
	}
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{"model": "no-such-model", "messages": []any{}}, authOpenAI)
	if status != 404 || !strings.Contains(string(body), "model_not_found") {
		t.Errorf("unknown model wrong: %d %s", status, body)
	}
	status, _, body = env.call("POST", "/v1/chat/completions", map[string]any{"model": "smart-chat"}, map[string]string{"Authorization": "Bearer ee-00000000000000000000000000000000"})
	if status != 401 {
		t.Errorf("invalid key status = %d, want 401 (body=%s)", status, body)
	}
	status, _, body = env.call("GET", "/v1/models", nil, authOpenAI)
	var models struct {
		Object string `json:"object"`
		Data   []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(body, &models)
	if status != 200 || models.Object != "list" || len(models.Data) != 2 {
		t.Fatalf("models endpoint wrong: %d %s", status, body)
	}
	// OPTIONS preflight for browser clients.
	status, hdrOpt, _ := env.call("OPTIONS", "/v1/chat/completions", nil, map[string]string{"Origin": "https://example.com", "Access-Control-Request-Headers": "authorization, content-type"})
	if status != 204 || hdrOpt.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("cors preflight wrong: %d %v", status, hdrOpt)
	}

	// --- key rotation and cleanup cascades ---
	var rotated struct {
		APIKey string `json:"api_key"`
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-accounts/%d/rotate-key", va.ID), nil, 200, &rotated)
	if rotated.APIKey == va.APIKey || !domain.ValidAPIKey(rotated.APIKey) {
		t.Fatalf("key rotation wrong: %q", rotated.APIKey)
	}
	if status, _, _ := env.call("POST", "/v1/chat/completions", map[string]any{"model": "smart-chat", "messages": []any{}}, authOpenAI); status != 401 {
		t.Errorf("old key should be rejected after rotation, got %d", status)
	}
	// Deleting a real account cascades models/mappings and prunes rule targets.
	var tempAcct domain.RealAccount
	env.mustAPI("POST", "/api/real-accounts", map[string]any{
		"name": "temp-account", "api_key": "sk-temp", "openai_base_url": "https://temp.example/v1",
		"openai_enabled": true, "anthropic_enabled": false,
	}, 201, &tempAcct)
	var tempModel domain.RealModel
	env.mustAPI("POST", "/api/real-models", map[string]any{"real_account_id": tempAcct.ID, "model_id": "temp-real"}, 201, &tempModel)
	var tempVM domain.VirtualModel
	env.mustAPI("POST", "/api/virtual-models", map[string]any{"virtual_account_id": va.ID, "model_id": "temp-virtual"}, 201, &tempVM)
	var addedTemp struct {
		Items []domain.Target `json:"items"`
	}
	env.mustAPI("POST", fmt.Sprintf("/api/virtual-models/%d/targets", tempVM.ID), map[string]any{"real_model_id": tempModel.ID}, 201, &addedTemp)
	env.mustAPI("PUT", fmt.Sprintf("/api/virtual-models/%d", tempVM.ID), map[string]any{
		"routing_mode": "rules", "routing_strategy": "priority",
		"routing_rules": []map[string]any{{"id": "r1", "name": "temp rule", "condition": "tokens > 1", "targets": []int64{addedTemp.Items[0].ID}, "enabled": true}},
	}, 200, nil)
	env.mustAPI("DELETE", fmt.Sprintf("/api/real-accounts/%d", tempAcct.ID), nil, 200, nil)
	tvm := decodeInto[struct {
		Model domain.VirtualModel `json:"model"`
	}](t, env.mustAPI("GET", fmt.Sprintf("/api/virtual-models/%d", tempVM.ID), nil, 200, nil)).Model
	if len(tvm.RoutingRules) != 1 || len(tvm.RoutingRules[0].Targets) != 0 || tvm.TargetCount != 0 {
		t.Fatalf("dangling rule target not cleaned: %+v", tvm)
	}
	// Cleanup created records.
	env.mustAPI("DELETE", fmt.Sprintf("/api/virtual-models/%d", tempVM.ID), nil, 200, nil)
	env.mustAPI("DELETE", fmt.Sprintf("/api/virtual-models/%d", errVM.ID), nil, 200, nil)
	env.mustAPI("DELETE", fmt.Sprintf("/api/real-models/%d", bad400Model.ID), nil, 200, nil)
	// Logout invalidates the session cookie.
	env.mustAPI("POST", "/api/auth/logout", nil, 200, nil)
	if status, _ := env.api("GET", "/api/auth/me", nil); status != 401 {
		t.Errorf("me after logout status = %d, want 401", status)
	}
	// Clean up the unique Redis prefix.
	cleanupRedis(t, rdb, cfg.Redis.KeyPrefix)
}

func cleanupRedis(t *testing.T, rdb *redis.Client, prefix string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	iter := rdb.Scan(ctx, 0, prefix+"*", 100).Iterator()
	for iter.Next(ctx) {
		_ = rdb.Del(ctx, iter.Val()).Err()
	}
	_ = os.Remove("/nonexistent")
}
