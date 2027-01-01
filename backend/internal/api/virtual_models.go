package api

import (
	"errors"
	"net/http"
	"strings"

	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/routing"
	"eerouter/internal/store"
)

type virtualModelInput struct {
	VirtualAccountID int64                `json:"virtual_account_id"`
	ModelID          string               `json:"model_id"`
	ContextWindow    *int64               `json:"context_window"`
	MaxOutputTokens  *int64               `json:"max_output_tokens"`
	Description      string               `json:"description"`
	Enabled          *bool                `json:"enabled"`
	RoutingMode      string               `json:"routing_mode"`
	RoutingStrategy  string               `json:"routing_strategy"`
	RoutingRules     []domain.RoutingRule `json:"routing_rules"`
	RuleFallback     *bool                `json:"rule_fallback"`
}

func (s *Server) handleListVirtualModels(w http.ResponseWriter, r *http.Request) {
	page, size := parsePage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	accountID := int64(0)
	if raw := r.URL.Query().Get("virtual_account_id"); raw != "" {
		if v, err := parseInt64(raw); err == nil {
			accountID = v
		}
	}
	items, total, err := s.store.ListVirtualModels(r.Context(), accountID, q, page, size)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, paginated(items, total, page, size))
}

func (s *Server) handleGetVirtualModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	m, err := s.store.GetVirtualModel(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "vm.notFound")
		return
	}
	targets, err := s.store.ListTargets(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"model": m, "targets": targets})
}

func (s *Server) handleCreateVirtualModel(w http.ResponseWriter, r *http.Request) {
	var req virtualModelInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	m := &domain.VirtualModel{
		VirtualAccountID: req.VirtualAccountID,
		ModelID:          strings.TrimSpace(req.ModelID),
		ContextWindow:    domain.DefaultContextWindow,
		MaxOutputTokens:  domain.DefaultMaxOutputTokens,
		RoutingMode:      domain.RoutingModePreset,
		RoutingStrategy:  domain.StrategyPriority,
		RoutingRules:     []domain.RoutingRule{},
		RuleFallback:     true,
		Description:      domain.CleanText(req.Description),
		Enabled:          true,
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
	if req.RoutingMode != "" {
		m.RoutingMode = req.RoutingMode
	}
	if req.RoutingStrategy != "" {
		m.RoutingStrategy = req.RoutingStrategy
	}
	if req.RuleFallback != nil {
		m.RuleFallback = *req.RuleFallback
	}
	if len(req.RoutingRules) > 0 {
		s.fail(w, r, domain.Invalid("vm.rulesNeedMappings"), "")
		return
	}
	if err := validateVirtualModel(m); err != nil {
		s.fail(w, r, err, "")
		return
	}
	exists, err := s.store.VirtualAccountExists(r.Context(), m.VirtualAccountID)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if !exists {
		writeError(w, r, http.StatusBadRequest, "validation_error", "vm.accountNotFound")
		return
	}
	if err := s.store.CreateVirtualModel(r.Context(), m); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "vm.duplicateModel")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func validateVirtualModel(m *domain.VirtualModel) error {
	if err := domain.ValidateModelID("field.virtualModelId", m.ModelID); err != nil {
		return err
	}
	if len([]rune(m.Description)) > 500 {
		return domain.Invalid("validation.descTooLong")
	}
	if err := domain.ValidateLimits(m.ContextWindow, m.MaxOutputTokens); err != nil {
		return err
	}
	if !domain.ValidRoutingMode(m.RoutingMode) {
		return domain.Invalid("vm.invalidRoutingMode")
	}
	if !domain.ValidStrategy(m.RoutingStrategy) {
		return domain.Invalid("vm.invalidRoutingStrategy")
	}
	return nil
}

func (s *Server) handleUpdateVirtualModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req virtualModelInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	m, err := s.store.GetVirtualModel(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "vm.notFound")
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
	// Description is always part of the full edit payload; routing-only updates
	// from the routing panel omit description/model fields and keep them as-is.
	if req.Description != "" || req.ModelID != "" || req.VirtualAccountID != 0 {
		m.Description = domain.CleanText(req.Description)
	}

	routingTouched := req.RoutingMode != "" || req.RoutingStrategy != "" || req.RoutingRules != nil || req.RuleFallback != nil
	if req.RoutingMode != "" {
		m.RoutingMode = req.RoutingMode
	}
	if req.RoutingStrategy != "" {
		m.RoutingStrategy = req.RoutingStrategy
	}
	if req.RuleFallback != nil {
		m.RuleFallback = *req.RuleFallback
	}
	if req.RoutingRules != nil {
		targets, err := s.store.ListTargets(r.Context(), id)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
		validTargets := make(map[int64]bool, len(targets))
		for _, t := range targets {
			validTargets[t.ID] = true
		}
		rules := make([]domain.RoutingRule, len(req.RoutingRules))
		copy(rules, req.RoutingRules)
		if err := routing.ValidateRules(rules, validTargets); err != nil {
			s.fail(w, r, err, "")
			return
		}
		m.RoutingRules = rules
	} else if routingTouched {
		// Switching mode without resending rules keeps existing rules.
	}
	if err := validateVirtualModel(m); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.UpdateVirtualModel(r.Context(), m); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, r, http.StatusConflict, "conflict", "vm.duplicateModel")
			return
		}
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleDeleteVirtualModel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.DeleteVirtualModel(r.Context(), id); err != nil {
		s.fail(w, r, err, "vm.notFound")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- targets ---------------------------------------------------------------

type addTargetsInput struct {
	RealModelID  int64   `json:"real_model_id"`
	RealModelIDs []int64 `json:"real_model_ids"`
	Priority     *int    `json:"priority"`
	Weight       *int    `json:"weight"`
	Enabled      *bool   `json:"enabled"`
}

func validateTargetNumbers(priority, weight int) error {
	if priority < 0 || priority > 1_000_000 {
		return domain.Invalid("vm.priorityRange")
	}
	if weight < 1 || weight > 10000 {
		return domain.Invalid("vm.weightRange")
	}
	return nil
}

func (s *Server) handleAddTargets(w http.ResponseWriter, r *http.Request) {
	vmID, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req addTargetsInput
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	ids := make([]int64, 0, len(req.RealModelIDs)+1)
	seen := make(map[int64]bool)
	for _, id := range append([]int64{req.RealModelID}, req.RealModelIDs...) {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "vm.selectRealModel")
		return
	}
	priority, weight, enabled := 100, 1, true
	if req.Priority != nil {
		priority = *req.Priority
	}
	if req.Weight != nil {
		weight = *req.Weight
	}
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	if err := validateTargetNumbers(priority, weight); err != nil {
		s.fail(w, r, err, "")
		return
	}
	inputs := make([]store.TargetInput, len(ids))
	for i, id := range ids {
		inputs[i] = store.TargetInput{RealModelID: id, Priority: priority, Weight: weight, Enabled: enabled}
	}
	if err := s.store.AddTargets(r.Context(), vmID, inputs); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, r, http.StatusNotFound, "not_found", "vm.modelOrRealNotFound")
		case errors.Is(err, store.ErrConflict):
			writeError(w, r, http.StatusConflict, "conflict", "vm.mappingExists")
		default:
			s.fail(w, r, err, "")
		}
		return
	}
	targets, err := s.store.ListTargets(r.Context(), vmID)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": targets})
}

func (s *Server) handleUpdateTarget(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var req struct {
		Priority *int  `json:"priority"`
		Weight   *int  `json:"weight"`
		Enabled  *bool `json:"enabled"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	t, err := s.store.GetTarget(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "target.notFound")
		return
	}
	priority, weight, enabled := t.Priority, t.Weight, t.Enabled
	if req.Priority != nil {
		priority = *req.Priority
	}
	if req.Weight != nil {
		weight = *req.Weight
	}
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	if err := validateTargetNumbers(priority, weight); err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.UpdateTarget(r.Context(), id, priority, weight, enabled); err != nil {
		s.fail(w, r, err, "target.notFound")
		return
	}
	t.Priority, t.Weight, t.Enabled = priority, weight, enabled
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleDeleteTarget(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.store.DeleteTarget(r.Context(), id); err != nil {
		s.fail(w, r, err, "target.notFound")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- routing preview -------------------------------------------------------

func (s *Server) handleRoutePreview(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	vm, err := s.store.GetVirtualModel(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "vm.notFound")
		return
	}
	var req routing.Context
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	req.Model = vm.ModelID
	if req.Protocol == "" {
		req.Protocol = domain.ProtocolOpenAI
	}
	if req.Protocol != domain.ProtocolOpenAI && req.Protocol != domain.ProtocolAnthropic {
		writeError(w, r, http.StatusBadRequest, "validation_error", "vm.invalidProtocol")
		return
	}
	if req.Headers != nil {
		lower := make(map[string]string, len(req.Headers))
		for k, v := range req.Headers {
			lower[strings.ToLower(k)] = v
		}
		req.Headers = lower
	} else {
		req.Headers = map[string]string{}
	}

	targets, err := s.store.ListTargets(r.Context(), id)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	locale := i18n.FromRequest(r)
	skipped := make([]map[string]any, 0)
	for _, t := range targets {
		reason := ""
		if !t.Enabled {
			reason = i18n.T(locale, "preview.skipDisabledTarget")
		} else if !t.RealModelEnabled {
			reason = i18n.T(locale, "preview.skipDisabledRealModel")
		} else if !t.RealAccountEnabled {
			reason = i18n.T(locale, "preview.skipDisabledRealAccount")
		} else if !t.Supports(req.Protocol) {
			if req.Protocol == domain.ProtocolOpenAI {
				reason = i18n.T(locale, "preview.skipOpenAI")
			} else {
				reason = i18n.T(locale, "preview.skipAnthropic")
			}
		}
		if reason != "" {
			skipped = append(skipped, map[string]any{
				"target_id": t.ID, "real_account_name": t.RealAccountName,
				"real_model_id": t.ModelID, "reason": reason,
			})
		}
	}

	engine := routing.NewEngine(nil) // preview does not advance round-robin cursors
	res, oerr := engine.Order(r.Context(), vm, targets, req, req.Protocol, true)
	if oerr != nil && !errors.Is(oerr, routing.ErrNoCandidates) {
		s.fail(w, r, oerr, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"routing_mode":      vm.RoutingMode,
		"routing_strategy":  vm.RoutingStrategy,
		"rule_fallback":     vm.RuleFallback,
		"matched_rule_id":   res.MatchedRuleID,
		"matched_rule_name": res.MatchedRuleName,
		"candidates":        res.Candidates,
		"skipped":           skipped,
	})
}
