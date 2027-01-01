package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"eerouter/internal/capture"
	"eerouter/internal/domain"
	"eerouter/internal/store"
)

const pendingScanLimit = 20000

func (s *Server) statsLoc() *time.Location {
	return time.FixedZone("stats", s.cfg.Server.StatsUTCOffsetHours*3600)
}

func (s *Server) parseDay(raw string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), s.statsLoc())
}

func (s *Server) handleGetCaptureSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.capture.Settings())
}

func (s *Server) handleUpdateCaptureSettings(w http.ResponseWriter, r *http.Request) {
	var in capture.Settings
	if err := decodeJSON(w, r, &in); err != nil {
		writeKeyedError(w, r, http.StatusBadRequest, "bad_request", err)
		return
	}
	saved, err := s.capture.Update(r.Context(), in)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) cacheFilterFromRequest(r *http.Request) (store.CacheListFilter, error) {
	q := r.URL.Query()
	f := store.CacheListFilter{
		Q:        strings.TrimSpace(q.Get("q")),
		Protocol: strings.TrimSpace(q.Get("protocol")),
		Status:   strings.TrimSpace(q.Get("status")),
	}
	if f.Protocol != "" && f.Protocol != domain.ProtocolOpenAI && f.Protocol != domain.ProtocolAnthropic {
		return f, domain.Invalid("cache.invalidProtocol")
	}
	if f.Status != "" && f.Status != "success" && f.Status != "error" {
		return f, domain.Invalid("cache.invalidStatus")
	}
	if raw := strings.TrimSpace(q.Get("from")); raw != "" {
		t, err := s.parseDay(raw)
		if err != nil {
			return f, domain.Invalid("cache.invalidDateFrom")
		}
		utc := t.UTC()
		f.From = &utc
	}
	if raw := strings.TrimSpace(q.Get("to")); raw != "" {
		t, err := s.parseDay(raw)
		if err != nil {
			return f, domain.Invalid("cache.invalidDateTo")
		}
		utc := t.AddDate(0, 0, 1).UTC()
		f.To = &utc
	}
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return f, domain.Invalid("cache.dateOrder")
	}
	return f, nil
}

func (s *Server) handleListCacheRecords(w http.ResponseWriter, r *http.Request) {
	page, size := parsePage(r)
	filter, err := s.cacheFilterFromRequest(r)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	if source == "" {
		source = "all"
	}
	if source != "all" && source != "redis" && source != "mysql" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "cache.invalidSource")
		return
	}

	var pending []domain.CacheRecord
	var pendingCount int64
	if source != "mysql" && s.capture != nil {
		recs, err := s.capture.ListPending(r.Context(), filter, pendingScanLimit)
		if err != nil {
			s.log.Warn("读取 Redis 缓存队列失败", "error", err)
			if source == "redis" {
				writeError(w, r, http.StatusServiceUnavailable, "cache_unavailable", "cache.queueUnavailable")
				return
			}
		} else {
			pending = recs
		}
		if cnt, err := s.capture.PendingCount(r.Context()); err == nil {
			pendingCount = cnt
		}
	}

	var dbTotal int64
	if source != "redis" {
		dbTotal, err = s.store.CountCacheRecords(r.Context(), filter)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
	}

	pCount := len(pending)
	offset := (page - 1) * size
	items := make([]domain.CacheRecordMeta, 0, size)
	total := int64(pCount) + dbTotal
	dbOffset, dbLimit := 0, 0

	if source == "redis" {
		total = int64(pCount)
		if offset < pCount {
			end := offset + size
			if end > pCount {
				end = pCount
			}
			for _, rec := range pending[offset:end] {
				items = append(items, rec.Meta("redis"))
			}
		}
	} else if source == "mysql" {
		total = dbTotal
		dbOffset, dbLimit = offset, size
	} else { // all: pending (newest, unflushed) first, then persisted records
		if offset < pCount {
			end := offset + size
			if end > pCount {
				end = pCount
			}
			for _, rec := range pending[offset:end] {
				items = append(items, rec.Meta("redis"))
			}
			dbLimit = size - len(items)
			dbOffset = 0
		} else {
			dbOffset = offset - pCount
			dbLimit = size
		}
	}

	if dbLimit > 0 && int64(dbOffset) < dbTotal {
		dbMetas, err := s.store.ListCacheRecords(r.Context(), filter, dbOffset, dbLimit)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
		items = append(items, dbMetas...)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": page, "page_size": size,
		"pending_count": pendingCount, "source": source,
	})
}

func (s *Server) handleGetCacheRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || len(id) > 64 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "cache.invalidRecordID")
		return
	}
	rec, err := s.store.GetCacheRecord(r.Context(), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, err, "")
		return
	}
	if rec != nil {
		rec.Source = "mysql"
		writeJSON(w, http.StatusOK, rec)
		return
	}
	if s.capture != nil {
		pending, perr := s.capture.GetPending(r.Context(), id)
		if perr == nil {
			pending.Source = "redis"
			writeJSON(w, http.StatusOK, pending)
			return
		}
		if !errors.Is(perr, store.ErrNotFound) {
			s.log.Warn("读取 Redis 缓存记录失败", "error", perr)
		}
	}
	writeError(w, r, http.StatusNotFound, "not_found", "cache.recordNotFound")
}

func (s *Server) handleFlushCache(w http.ResponseWriter, r *http.Request) {
	if s.capture == nil {
		writeError(w, r, http.StatusServiceUnavailable, "cache_unavailable", "cache.serviceUnavailable")
		return
	}
	n, err := s.capture.FlushOnce(r.Context())
	if err != nil {
		s.log.Error("手动缓存落库失败", "error", err)
		writeError(w, r, http.StatusInternalServerError, "flush_failed", "cache.flushFailed", err.Error())
		return
	}
	pendingCount, _ := s.capture.PendingCount(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"flushed": n, "pending_count": pendingCount})
}
