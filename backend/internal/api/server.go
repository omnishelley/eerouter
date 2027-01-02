// Package api implements the admin REST API used by the Vue management console.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"eerouter/internal/capture"
	"eerouter/internal/config"
	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/idgen"
	"eerouter/internal/store"
)

const (
	cookieName  = "ee_session"
	sessionUser = "user"
)

// Version is reported by the health and system-info endpoints. main sets it
// from the build-time ldflags value so the API matches the binary version.
var Version = "0.1.0"

type ctxKey int

const ctxKeySession ctxKey = 1

type Server struct {
	cfg      *config.Config
	store    *store.Store
	capture  *capture.Service
	sessions SessionStore
	log      *slog.Logger
	mux      *http.ServeMux
}

func NewServer(cfg *config.Config, st *store.Store, cp *capture.Service, sessions SessionStore, log *slog.Logger) *Server {
	s := &Server{cfg: cfg, store: st, capture: cp, sessions: sessions, log: log, mux: http.NewServeMux()}
	s.registerRoutes()
	return s
}

// Handler returns the admin API handler with session authentication applied.
func (s *Server) Handler() http.Handler {
	return s.adminAuth(s.mux)
}

func (s *Server) registerRoutes() {
	m := s.mux
	m.HandleFunc("POST /api/auth/login", s.handleLogin)
	m.HandleFunc("POST /api/auth/logout", s.handleLogout)
	m.HandleFunc("GET /api/auth/me", s.handleMe)
	m.HandleFunc("GET /api/health", s.handleHealth)
	m.HandleFunc("GET /api/system/info", s.handleSystemInfo)

	m.HandleFunc("GET /api/virtual-accounts/generate-key", s.handleGenerateKey)
	m.HandleFunc("GET /api/virtual-accounts", s.handleListVirtualAccounts)
	m.HandleFunc("POST /api/virtual-accounts", s.handleCreateVirtualAccount)
	m.HandleFunc("GET /api/virtual-accounts/{id}", s.handleGetVirtualAccount)
	m.HandleFunc("PUT /api/virtual-accounts/{id}", s.handleUpdateVirtualAccount)
	m.HandleFunc("DELETE /api/virtual-accounts/{id}", s.handleDeleteVirtualAccount)
	m.HandleFunc("POST /api/virtual-accounts/{id}/rotate-key", s.handleRotateVirtualAccountKey)

	m.HandleFunc("GET /api/real-accounts", s.handleListRealAccounts)
	m.HandleFunc("POST /api/real-accounts", s.handleCreateRealAccount)
	m.HandleFunc("GET /api/real-accounts/{id}", s.handleGetRealAccount)
	m.HandleFunc("PUT /api/real-accounts/{id}", s.handleUpdateRealAccount)
	m.HandleFunc("DELETE /api/real-accounts/{id}", s.handleDeleteRealAccount)

	m.HandleFunc("GET /api/real-models", s.handleListRealModels)
	m.HandleFunc("POST /api/real-models", s.handleCreateRealModel)
	m.HandleFunc("GET /api/real-models/{id}", s.handleGetRealModel)
	m.HandleFunc("PUT /api/real-models/{id}", s.handleUpdateRealModel)
	m.HandleFunc("DELETE /api/real-models/{id}", s.handleDeleteRealModel)

	m.HandleFunc("GET /api/virtual-models", s.handleListVirtualModels)
	m.HandleFunc("POST /api/virtual-models", s.handleCreateVirtualModel)
	m.HandleFunc("GET /api/virtual-models/{id}", s.handleGetVirtualModel)
	m.HandleFunc("PUT /api/virtual-models/{id}", s.handleUpdateVirtualModel)
	m.HandleFunc("DELETE /api/virtual-models/{id}", s.handleDeleteVirtualModel)
	m.HandleFunc("POST /api/virtual-models/{id}/targets", s.handleAddTargets)
	m.HandleFunc("POST /api/virtual-models/{id}/route-preview", s.handleRoutePreview)
	m.HandleFunc("PUT /api/targets/{id}", s.handleUpdateTarget)
	m.HandleFunc("DELETE /api/targets/{id}", s.handleDeleteTarget)

	// Cache capture is unavailable in lite mode (no Redis queue and no
	// cache_records table), so the routes are only registered when a capture
	// service exists; everything else falls through to the 404 below.
	if s.capture != nil {
		m.HandleFunc("GET /api/cache/settings", s.handleGetCaptureSettings)
		m.HandleFunc("PUT /api/cache/settings", s.handleUpdateCaptureSettings)
		m.HandleFunc("GET /api/cache/records", s.handleListCacheRecords)
		m.HandleFunc("GET /api/cache/records/{id}", s.handleGetCacheRecord)
		m.HandleFunc("POST /api/cache/flush", s.handleFlushCache)
	}

	m.HandleFunc("GET /api/stats/overview", s.handleStatsOverview)
	m.HandleFunc("GET /api/stats/usage", s.handleStatsUsage)
	m.HandleFunc("GET /api/stats/usage/entities", s.handleStatsUsageEntities)
	m.HandleFunc("POST /api/stats/cleanup", s.handleStatsCleanup)

	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusNotFound, "not_found", "api.notFound")
	})
}

// --- auth ------------------------------------------------------------------

func (s *Server) adminAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login", "/api/health":
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "api.unauthorized")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		user, err := s.sessions.Get(ctx, c.Value)
		cancel()
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, r, http.StatusUnauthorized, "unauthorized", "api.sessionExpired")
			} else {
				s.log.Error("读取会话失败", "error", err)
				writeError(w, r, http.StatusServiceUnavailable, "session_unavailable", "api.sessionUnavailable")
			}
			return
		}
		ctx = context.WithValue(r.Context(), ctxKeySession, sessionInfo{Username: user, Token: c.Value})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type sessionInfo struct {
	Username string
	Token    string
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(s.cfg.Admin.Username)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(s.cfg.Admin.Password)) == 1
	if !userOK || !passOK {
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "api.invalidCredentials")
		return
	}
	token := idgen.Token(32)
	ttl := time.Duration(s.cfg.Admin.SessionTTLHours) * time.Hour
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.sessions.Create(ctx, token, req.Username, ttl); err != nil {
		s.log.Error("创建会话失败", "error", err)
		writeError(w, r, http.StatusServiceUnavailable, "session_unavailable", "api.sessionUnavailable")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.isHTTPS(r),
		MaxAge:   int(ttl.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{"username": req.Username})
}

func (s *Server) isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if s.cfg.Server.TrustProxyHeaders {
		return strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]), "https")
	}
	return false
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		_ = s.sessions.Delete(ctx, c.Value)
		cancel()
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.isHTTPS(r), MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	info, _ := r.Context().Value(ctxKeySession).(sessionInfo)
	writeJSON(w, http.StatusOK, map[string]any{"username": info.Username})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	dbOK := s.store.Ping(ctx) == nil
	status := http.StatusOK
	label := "ok"
	if s.cfg.Lite() {
		if !dbOK {
			status = http.StatusServiceUnavailable
			label = "degraded"
		}
		writeJSON(w, status, map[string]any{
			"status": label, "mode": config.ModeLite, "sqlite": dbOK, "mysql": false, "redis": false,
			"version": Version, "time": time.Now().UTC(),
		})
		return
	}
	redisOK := s.sessions.Ping(ctx) == nil
	if !dbOK || !redisOK {
		status = http.StatusServiceUnavailable
		label = "degraded"
	}
	writeJSON(w, status, map[string]any{
		"status": label, "mode": config.ModeStandard, "mysql": dbOK, "redis": redisOK,
		"version": Version, "time": time.Now().UTC(),
	})
}

func (s *Server) baseURL(r *http.Request) string {
	set := s.cfg.Server.PublicBaseURL
	if set != "" && set != "auto" {
		return strings.TrimRight(set, "/")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if s.cfg.Server.TrustProxyHeaders {
		if p := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]); p != "" {
			scheme = p
		}
		if h := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Host"), ",")[0]); h != "" {
			host = h
		}
	}
	return scheme + "://" + host
}

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	base := s.baseURL(r)
	info := map[string]any{
		"version":            Version,
		"mode":               s.cfg.Mode,
		"public_base_url":    base,
		"openai_base_url":    base + "/v1",
		"openai_format":      "OpenAI Chat Completions",
		"openai_endpoint":    "/chat/completions",
		"anthropic_base_url": base,
		"anthropic_format":   "Anthropic Messages",
		"anthropic_endpoint": "/v1/messages",
		"database":           s.cfg.MySQL.Database,
		"mysql_addr":         s.cfg.MySQL.Host + ":" + strconv.Itoa(s.cfg.MySQL.Port),
		"redis_addr":         s.cfg.Redis.Host + ":" + strconv.Itoa(s.cfg.Redis.Port),
		"redis_db":           s.cfg.Redis.DB,
		"config_file":        s.cfg.SourcePath,
		"key_prefix":         "ee-",
	}
	if s.cfg.Lite() {
		info["database"] = s.cfg.SQLite.Path
		info["sqlite_path"] = s.cfg.SQLite.Path
		info["mysql_addr"] = ""
		info["redis_addr"] = ""
		info["redis_db"] = 0
	}
	writeJSON(w, http.StatusOK, info)
}

// --- helpers ---------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes an error response with a message translated for the
// request's preferred language. key is a message key from internal/i18n.
func writeError(w http.ResponseWriter, r *http.Request, status int, code, key string, args ...any) {
	locale := i18n.FromRequest(r)
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": i18n.T(locale, key, args...)},
	})
}

// writeKeyedError writes an error response using a keyed error's message.
func writeKeyedError(w http.ResponseWriter, r *http.Request, status int, code string, err error) {
	locale := i18n.FromRequest(r)
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": i18n.Translate(locale, err)},
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return i18n.E("api.emptyBody")
		}
		return i18n.E("api.invalidJSON", err.Error())
	}
	return nil
}

// fail maps store/domain errors to HTTP responses and logs unexpected ones.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error, notFoundKey string) {
	switch {
	case err == nil:
		return
	case errors.Is(err, store.ErrNotFound):
		if notFoundKey == "" {
			notFoundKey = "api.recordNotFound"
		}
		writeError(w, r, http.StatusNotFound, "not_found", notFoundKey)
	case errors.Is(err, store.ErrConflict):
		writeError(w, r, http.StatusConflict, "conflict", "api.conflict")
	case domain.IsValidation(err):
		writeKeyedError(w, r, http.StatusBadRequest, "validation_error", err)
	default:
		s.log.Error("请求处理失败", "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "api.internal")
	}
}

func parsePage(r *http.Request) (page, size int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size
}

func parseInt64(raw string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.Invalid("api.invalidID")
	}
	return id, nil
}

func paginated[T any](items []T, total int64, page, size int) map[string]any {
	if items == nil {
		items = []T{}
	}
	return map[string]any{"items": items, "total": total, "page": page, "page_size": size}
}
