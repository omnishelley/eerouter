package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/store"
)

func (s *Server) handleStatsOverview(w http.ResponseWriter, r *http.Request) {
	days := 7
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 90 {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.daysRange")
			return
		}
		days = v
	}
	loc := s.statsLoc()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	startLocal := today.AddDate(0, 0, -(days - 1))
	endLocal := today.AddDate(0, 0, 1)
	startUTC, endUTC := startLocal.UTC(), endLocal.UTC()
	prevStart := startLocal.AddDate(0, 0, -days).UTC()

	summary, err := s.store.Summarize(r.Context(), startUTC, endUTC)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	previous, err := s.store.Summarize(r.Context(), prevStart, startUTC)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	rawTrend, err := s.store.Trend(r.Context(), startUTC, endUTC, s.cfg.Server.StatsUTCOffsetHours)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	byDay := make(map[string]store.TrendPoint, len(rawTrend))
	for _, p := range rawTrend {
		byDay[p.Date] = p
	}
	trend := make([]store.TrendPoint, 0, days)
	for i := 0; i < days; i++ {
		d := startLocal.AddDate(0, 0, i).Format("2006-01-02")
		p, ok := byDay[d]
		if !ok {
			p = store.TrendPoint{Date: d}
		}
		trend = append(trend, p)
	}
	share, err := s.store.ProtocolShare(r.Context(), startUTC, endUTC)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	topVMs, err := s.store.UsageByDimension(r.Context(), "virtual_model", startUTC, endUTC, "", 5)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	topRMs, err := s.store.UsageByDimension(r.Context(), "real_model", startUTC, endUTC, "", 5)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	topRAs, err := s.store.UsageByDimension(r.Context(), "real_account", startUTC, endUTC, "", 5)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	recent, err := s.store.RecentUsage(r.Context(), 8)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"days":               days,
		"from":               startLocal.Format("2006-01-02"),
		"to":                 today.Format("2006-01-02"),
		"summary":            summary,
		"previous":           previous,
		"trend":              trend,
		"protocol_share":     share,
		"top_virtual_models": topVMs,
		"top_real_models":    topRMs,
		"top_real_accounts":  topRAs,
		"recent":             recent,
	})
}

func (s *Server) handleStatsUsage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dim := strings.TrimSpace(q.Get("dimension"))
	if dim == "" {
		dim = "virtual_model"
	}
	if !store.ValidDimension(dim) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidDimension")
		return
	}
	loc := s.statsLoc()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	startLocal := today.AddDate(0, 0, -29)
	endLocal := today.AddDate(0, 0, 1)
	if raw := strings.TrimSpace(q.Get("from")); raw != "" {
		t, err := time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidFrom")
			return
		}
		startLocal = t
	}
	if raw := strings.TrimSpace(q.Get("to")); raw != "" {
		t, err := time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidTo")
			return
		}
		if t.Before(startLocal) {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.dateOrder")
			return
		}
		if t.Sub(startLocal) > 3660*24*time.Hour {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.spanTooLong")
			return
		}
		endLocal = t.AddDate(0, 0, 1)
	}
	if endLocal.Before(startLocal) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.dateOrder")
		return
	}
	startUTC, endUTC := startLocal.UTC(), endLocal.UTC()
	search := strings.TrimSpace(q.Get("q"))
	rows, err := s.store.UsageByDimension(r.Context(), dim, startUTC, endUTC, search, 0)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	totals := store.BreakdownRow{EntityName: i18n.T(i18n.FromRequest(r), "stats.total")}
	for _, row := range rows {
		totals.Requests += row.Requests
		totals.Successes += row.Successes
		totals.Errors += row.Errors
		totals.PromptTokens += row.PromptTokens
		totals.CompletionTokens += row.CompletionTokens
		totals.TotalTokens += row.TotalTokens
	}
	if totals.Requests > 0 {
		totals.SuccessRate = float64(totals.Successes) / float64(totals.Requests)
	}
	toLabel := endLocal.AddDate(0, 0, -1).Format("2006-01-02")
	writeJSON(w, http.StatusOK, map[string]any{
		"dimension": dim,
		"from":      startLocal.Format("2006-01-02"),
		"to":        toLabel,
		"items":     rows,
		"totals":    totals,
	})
}

// handleStatsUsageEntities lists entities that have usage records for one
// dimension, for the cleanup target picker.
func (s *Server) handleStatsUsageEntities(w http.ResponseWriter, r *http.Request) {
	dim := strings.TrimSpace(r.URL.Query().Get("dimension"))
	if dim == "" {
		dim = "virtual_model"
	}
	if !store.ValidDimension(dim) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidDimension")
		return
	}
	items, err := s.store.UsageEntities(r.Context(), dim)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dimension": dim, "items": items})
}

// handleStatsCleanup counts (dry_run) or deletes usage records older than a
// local date, optionally restricted to one entity of one dimension.
func (s *Server) handleStatsCleanup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Before    string `json:"before"`
		Dimension string `json:"dimension"`
		EntityID  int64  `json:"entity_id"`
		DryRun    bool   `json:"dry_run"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	rawBefore := strings.TrimSpace(req.Before)
	if rawBefore == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidBefore")
		return
	}
	loc := s.statsLoc()
	t, err := s.parseDay(rawBefore)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidBefore")
		return
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if t.After(today) {
		writeError(w, r, http.StatusBadRequest, "validation_error", "stats.beforeFuture")
		return
	}
	dim := strings.TrimSpace(req.Dimension)
	if dim == "all" {
		dim = ""
	}
	entityID := req.EntityID
	if dim == "" {
		entityID = 0
	} else {
		if !store.ValidDimension(dim) {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidDimension")
			return
		}
		if entityID <= 0 {
			writeError(w, r, http.StatusBadRequest, "validation_error", "stats.invalidEntity")
			return
		}
	}
	filter := store.UsageCleanupFilter{Before: t.UTC(), Dimension: dim, EntityID: entityID}
	resp := map[string]any{
		"dry_run": req.DryRun, "before": t.Format("2006-01-02"),
		"dimension": dim, "entity_id": entityID,
	}
	if req.DryRun {
		n, err := s.store.CountUsageBefore(r.Context(), filter)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
		resp["matched"] = n
		writeJSON(w, http.StatusOK, resp)
		return
	}
	n, err := s.store.DeleteUsageBefore(r.Context(), filter)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	resp["deleted"] = n
	writeJSON(w, http.StatusOK, resp)
}

var _ = domain.ProtocolOpenAI
