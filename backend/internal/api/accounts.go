package api

import (
	"errors"
	"net/http"
	"strings"

	"eerouter/internal/config"
	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/idgen"
	"eerouter/internal/store"
)

// --- virtual accounts ------------------------------------------------------

func (s *Server) handleGenerateKey(w http.ResponseWriter, r *http.Request) {
	key, err := s.uniqueAPIKey(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"api_key": key})
}

func (s *Server) uniqueAPIKey(r *http.Request) (string, error) {
	for i := 0; i < 8; i++ {
		key := idgen.APIKey()
		exists, err := s.store.VirtualAccountKeyExists(r.Context(), key)
		if err != nil {
			return "", err
		}
		if !exists {
			return key, nil
		}
	}
	return "", i18n.E("api.generateKeyFailed")
}

func (s *Server) handleListVirtualAccounts(w http.ResponseWriter, r *http.Request) {
	page, size := parsePage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, total, err := s.store.ListVirtualAccounts(r.Context(), q, page, size)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, paginated(items, total, page, size))
}

func (s *Server) handleGetVirtualAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	a, err := s.store.GetVirtualAccount(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "va.notFound")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleCreateVirtualAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		APIKey      string `json:"api_key"`
		Description string `json:"description"`
		Enabled     *bool  `json:"enabled"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	a := &domain.VirtualAccount{
		Name:        domain.CleanText(req.Name),
		APIKey:      strings.TrimSpace(req.APIKey),
		Description: domain.CleanText(req.Description),
		Enabled:     true,
	}
	if req.Enabled != nil {
		a.Enabled = *req.Enabled
	}
	if err := domain.ValidateName("field.accountName", a.Name); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if len([]rune(a.Description)) > 500 {
		s.fail(w, r, domain.Invalid("validation.descTooLong"), "")
		return
	}
	if a.APIKey == "" {
		key, err := s.uniqueAPIKey(r)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
		a.APIKey = key
	} else if !domain.ValidAPIKey(a.APIKey) {
		s.fail(w, r, domain.Invalid("validation.apiKeyInvalid"), "")
		return
	}
	if err := s.store.CreateVirtualAccount(r.Context(), a); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "va.keyExists")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) handleUpdateVirtualAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Enabled     *bool  `json:"enabled"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	a, err := s.store.GetVirtualAccount(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "va.notFound")
		return
	}
	a.Name = domain.CleanText(req.Name)
	a.Description = domain.CleanText(req.Description)
	if req.Enabled != nil {
		a.Enabled = *req.Enabled
	}
	if err := domain.ValidateName("field.accountName", a.Name); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if len([]rune(a.Description)) > 500 {
		s.fail(w, r, domain.Invalid("validation.descTooLong"), "")
		return
	}
	if err := s.store.UpdateVirtualAccount(r.Context(), a); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "va.nameExists")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDeleteVirtualAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.DeleteVirtualAccount(r.Context(), id); err != nil {
		s.fail(w, r, err, "va.notFound")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRotateVirtualAccountKey(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if _, err := s.store.GetVirtualAccount(r.Context(), id); err != nil {
		s.fail(w, r, err, "va.notFound")
		return
	}
	key, err := s.uniqueAPIKey(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.UpdateVirtualAccountKey(r.Context(), id, key); err != nil {
		s.fail(w, r, err, "va.notFound")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"api_key": key})
}

// --- real accounts ---------------------------------------------------------

type realAccountInput struct {
	Name             string `json:"name"`
	APIKey           string `json:"api_key"`
	OpenAIBaseURL    string `json:"openai_base_url"`
	OpenAIEnabled    *bool  `json:"openai_enabled"`
	AnthropicBaseURL string `json:"anthropic_base_url"`
	AnthropicEnabled *bool  `json:"anthropic_enabled"`
	Description      string `json:"description"`
	Enabled          *bool  `json:"enabled"`
}

// applyRealAccountInput merges request fields into a (new or existing) account
// and validates protocol URLs, key and flags.
func applyRealAccountInput(a *domain.RealAccount, req realAccountInput, creating bool) error {
	a.Name = domain.CleanText(req.Name)
	a.Description = domain.CleanText(req.Description)
	a.OpenAIBaseURL = strings.TrimSpace(req.OpenAIBaseURL)
	a.AnthropicBaseURL = strings.TrimSpace(req.AnthropicBaseURL)
	if key := strings.TrimSpace(req.APIKey); key != "" || creating {
		a.APIKey = key
	}
	if req.OpenAIEnabled != nil {
		a.OpenAIEnabled = *req.OpenAIEnabled
	} else if creating {
		a.OpenAIEnabled = true
	}
	if req.AnthropicEnabled != nil {
		a.AnthropicEnabled = *req.AnthropicEnabled
	} else if creating {
		a.AnthropicEnabled = true
	}
	if req.Enabled != nil {
		a.Enabled = *req.Enabled
	} else if creating {
		a.Enabled = true
	}

	if err := domain.ValidateName("field.accountName", a.Name); err != nil {
		return err
	}
	if len([]rune(a.Description)) > 500 {
		return domain.Invalid("validation.descTooLong")
	}
	if a.APIKey == "" {
		return domain.Invalid("validation.apiKeyEmpty")
	}
	if len(a.APIKey) > 1000 {
		return domain.Invalid("validation.apiKeyTooLong")
	}
	if !a.OpenAIEnabled && !a.AnthropicEnabled {
		return domain.Invalid("ra.needProtocol")
	}
	var err error
	if a.OpenAIBaseURL != "" {
		if a.OpenAIBaseURL, err = config.NormalizeBaseURL(a.OpenAIBaseURL); err != nil {
			return domain.Invalid("ra.openaiUrlInvalid", err)
		}
	}
	if a.AnthropicBaseURL != "" {
		if a.AnthropicBaseURL, err = config.NormalizeBaseURL(a.AnthropicBaseURL); err != nil {
			return domain.Invalid("ra.anthropicUrlInvalid", err)
		}
	}
	if a.OpenAIEnabled && a.OpenAIBaseURL == "" {
		return domain.Invalid("ra.openaiUrlRequired")
	}
	if a.AnthropicEnabled && a.AnthropicBaseURL == "" {
		return domain.Invalid("ra.anthropicUrlRequired")
	}
	return nil
}

func (s *Server) handleListRealAccounts(w http.ResponseWriter, r *http.Request) {
	page, size := parsePage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, total, err := s.store.ListRealAccounts(r.Context(), q, page, size)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, paginated(items, total, page, size))
}

func (s *Server) handleGetRealAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	a, err := s.store.GetRealAccount(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "ra.notFound")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleCreateRealAccount(w http.ResponseWriter, r *http.Request) {
	var req realAccountInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	a := &domain.RealAccount{}
	if err := applyRealAccountInput(a, req, true); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.CreateRealAccount(r.Context(), a); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "ra.nameExists")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) handleUpdateRealAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req realAccountInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	a, err := s.store.GetRealAccount(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "ra.notFound")
		return
	}
	if err := applyRealAccountInput(a, req, false); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.UpdateRealAccount(r.Context(), a); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "ra.nameExists")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDeleteRealAccount(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.DeleteRealAccount(r.Context(), id); err != nil {
		s.fail(w, r, err, "ra.notFound")
		return
	}
	if err := s.store.CleanDanglingRuleTargets(r.Context()); err != nil {
		s.log.Warn("清理路由规则引用失败", "error", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- real models -----------------------------------------------------------

type realModelInput struct {
	RealAccountID   int64   `json:"real_account_id"`
	ModelID         string  `json:"model_id"`
	ContextWindow   *int64  `json:"context_window"`
	MaxOutputTokens *int64  `json:"max_output_tokens"`
	Description     *string `json:"description"`
	Enabled         *bool   `json:"enabled"`
}

func (s *Server) handleListRealModels(w http.ResponseWriter, r *http.Request) {
	page, size := parsePage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	accountID := int64(0)
	if raw := r.URL.Query().Get("account_id"); raw != "" {
		if v, err := parseInt64(raw); err == nil {
			accountID = v
		}
	}
	items, total, err := s.store.ListRealModels(r.Context(), accountID, q, page, size)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, paginated(items, total, page, size))
}

func (s *Server) handleGetRealModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	m, err := s.store.GetRealModel(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "rm.notFound")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleCreateRealModel(w http.ResponseWriter, r *http.Request) {
	var req realModelInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	m := &domain.RealModel{
		RealAccountID:   req.RealAccountID,
		ModelID:         strings.TrimSpace(req.ModelID),
		ContextWindow:   domain.DefaultContextWindow,
		MaxOutputTokens: domain.DefaultMaxOutputTokens,
		Enabled:         true,
	}
	if req.Description != nil {
		m.Description = domain.CleanText(*req.Description)
	}
	if req.ContextWindow != nil {
		m.ContextWindow = *req.ContextWindow
	}
	if req.MaxOutputTokens != nil {
		m.MaxOutputTokens = *req.MaxOutputTokens
	}
	if req.Enabled != nil {
		m.Enabled = *req.Enabled
	}
	if err := domain.ValidateModelID("field.realModelId", m.ModelID); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if len([]rune(m.Description)) > 500 {
		s.fail(w, r, domain.Invalid("validation.descTooLong"), "")
		return
	}
	if err := domain.ValidateLimits(m.ContextWindow, m.MaxOutputTokens); err != nil {
		s.fail(w, r, err, "")
		return
	}
	exists, err := s.store.RealAccountExists(r.Context(), m.RealAccountID)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if !exists {
		writeError(w, r, http.StatusBadRequest, "validation_error", "rm.accountNotFound")
		return
	}
	if err := s.store.CreateRealModel(r.Context(), m); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "rm.duplicateModel")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleUpdateRealModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req realModelInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	m, err := s.store.GetRealModel(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "rm.notFound")
		return
	}
	if req.ModelID != "" {
		m.ModelID = strings.TrimSpace(req.ModelID)
	}
	if req.ContextWindow != nil {
		m.ContextWindow = *req.ContextWindow
	}
	if req.MaxOutputTokens != nil {
		m.MaxOutputTokens = *req.MaxOutputTokens
	}
	if req.Enabled != nil {
		m.Enabled = *req.Enabled
	}
	if req.Description != nil {
		m.Description = domain.CleanText(*req.Description)
	}
	if err := domain.ValidateModelID("field.realModelId", m.ModelID); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if len([]rune(m.Description)) > 500 {
		s.fail(w, r, domain.Invalid("validation.descTooLong"), "")
		return
	}
	if err := domain.ValidateLimits(m.ContextWindow, m.MaxOutputTokens); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.UpdateRealModel(r.Context(), m); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "rm.duplicateModel")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleDeleteRealModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.DeleteRealModel(r.Context(), id); err != nil {
		s.fail(w, r, err, "rm.notFound")
		return
	}
	if err := s.store.CleanDanglingRuleTargets(r.Context()); err != nil {
		s.log.Warn("清理路由规则引用失败", "error", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
