package capture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"eerouter/internal/domain"
	"eerouter/internal/idgen"
	"eerouter/internal/store"
)

// Service buffers matching cache records in Redis and flushes them to MySQL.
type Service struct {
	store   *store.Store
	rdb     *redis.Client
	prefix  string
	log     *slog.Logger
	current atomic.Pointer[Settings]
	reload  chan struct{}
	flushMu sync.Mutex
	started atomic.Bool
}

func NewService(st *store.Store, rdb *redis.Client, prefix string, log *slog.Logger) *Service {
	s := &Service{store: st, rdb: rdb, prefix: prefix, log: log, reload: make(chan struct{}, 1)}
	def := DefaultSettings()
	s.current.Store(&def)
	return s
}

func (s *Service) itemKey(id string) string { return s.prefix + "cache:item:" + id }
func (s *Service) indexKey() string         { return s.prefix + "cache:index" }
func (s *Service) Settings() Settings       { return *s.current.Load() }

// Load reads persisted settings or falls back to defaults when none exist yet.
func (s *Service) Load(ctx context.Context) error {
	raw, err := s.store.GetSetting(ctx, SettingKey)
	if err != nil {
		return err
	}
	cur := DefaultSettings()
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &cur); err != nil {
			s.log.Warn("已保存的缓存设置无法解析，使用默认值", "error", err)
			cur = DefaultSettings()
		}
	}
	cur.Normalize()
	if err := cur.Validate(); err != nil {
		s.log.Warn("已保存的缓存设置无效，使用默认值", "error", err)
		cur = DefaultSettings()
	}
	s.current.Store(&cur)
	return nil
}

// Update validates and persists new settings and wakes the flusher to pick up
// a changed interval.
func (s *Service) Update(ctx context.Context, in Settings) (Settings, error) {
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Settings{}, err
	}
	in.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(in)
	if err != nil {
		return Settings{}, err
	}
	if err := s.store.SetSetting(ctx, SettingKey, string(raw)); err != nil {
		return Settings{}, err
	}
	s.current.Store(&in)
	select {
	case s.reload <- struct{}{}:
	default:
	}
	return in, nil
}

// Start launches the periodic flush/cleanup loop. It returns immediately.
func (s *Service) Start(ctx context.Context) {
	if err := s.Load(ctx); err != nil {
		s.log.Warn("加载缓存设置失败，使用默认值", "error", err)
	}
	if !s.started.CompareAndSwap(false, true) {
		return
	}
	go s.loop(ctx)
}

func (s *Service) loop(ctx context.Context) {
	for {
		interval := time.Duration(s.Settings().FlushIntervalSeconds) * time.Second
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.reload:
			timer.Stop()
			continue
		case <-timer.C:
		}
		fctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		if n, err := s.FlushOnce(fctx); err != nil {
			if ctx.Err() == nil {
				s.log.Warn("缓存定时落库失败", "error", err)
			}
		} else if n > 0 {
			s.log.Info("缓存定时落库完成", "records", n)
		}
		if n, err := s.CleanupExpired(fctx); err != nil {
			if ctx.Err() == nil {
				s.log.Warn("清理过期缓存失败", "error", err)
			}
		} else if n > 0 {
			s.log.Info("已清理过期缓存记录", "records", n)
		}
		cancel()
	}
}

// Record applies capture flags and filters, then writes the record to Redis
// with a TTL. It never blocks the proxy for long and returns any Redis error to
// the caller, which is expected to log and ignore it.
func (s *Service) Record(ctx context.Context, rec *domain.CacheRecord) error {
	set := s.Settings()
	if !set.Enabled {
		return nil
	}
	if !set.CaptureRequest {
		rec.RequestBody = ""
		rec.RequestTruncated = false
	}
	if !set.CaptureResponse {
		rec.ResponseBody = ""
		rec.ResponseTruncated = false
	}
	if !set.Matches(rec) {
		return nil
	}
	if rec.ID == "" {
		rec.ID = idgen.UUID()
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	key := s.itemKey(rec.ID)
	pipe := s.rdb.Pipeline()
	pipe.Set(wctx, key, raw, time.Duration(set.TTLSeconds)*time.Second)
	pipe.ZAdd(wctx, s.indexKey(), redis.Z{Score: float64(rec.CreatedAt.UnixMilli()), Member: rec.ID})
	if _, err := pipe.Exec(wctx); err != nil {
		return err
	}
	maxItems := set.QueueMaxItems
	if maxItems < 100 {
		maxItems = DefaultQueueMaxItems
	}
	// Keep only the newest maxItems index entries; dropped items expire via TTL.
	_ = s.rdb.ZRemRangeByRank(wctx, s.indexKey(), 0, int64(-(maxItems + 1))).Err()
	return nil
}

// ListPending returns unflushed records newest first, filtered in memory.
func (s *Service) ListPending(ctx context.Context, f store.CacheListFilter, limit int) ([]domain.CacheRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	ids, err := s.rdb.ZRevRange(ctx, s.indexKey(), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []domain.CacheRecord{}, nil
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = s.itemKey(id)
	}
	vals, err := s.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	out := make([]domain.CacheRecord, 0, len(ids))
	missing := make([]interface{}, 0)
	for i, id := range ids {
		if vals[i] == nil {
			missing = append(missing, id)
			continue
		}
		str, ok := vals[i].(string)
		if !ok {
			str = fmt.Sprint(vals[i])
		}
		var rec domain.CacheRecord
		if err := json.Unmarshal([]byte(str), &rec); err != nil {
			missing = append(missing, id)
			_ = s.rdb.Del(ctx, s.itemKey(id)).Err()
			continue
		}
		if matchPending(&rec, f) {
			out = append(out, rec)
		}
	}
	if len(missing) > 0 {
		_ = s.rdb.ZRem(ctx, s.indexKey(), missing...).Err()
	}
	return out, nil
}

func matchPending(rec *domain.CacheRecord, f store.CacheListFilter) bool {
	if f.Protocol != "" && rec.Protocol != f.Protocol {
		return false
	}
	switch f.Status {
	case "success":
		if !rec.Success {
			return false
		}
	case "error":
		if rec.Success {
			return false
		}
	}
	if f.From != nil && rec.CreatedAt.Before(f.From.UTC()) {
		return false
	}
	if f.To != nil && !rec.CreatedAt.Before(f.To.UTC()) {
		return false
	}
	if f.Q != "" {
		q := strings.ToLower(f.Q)
		fields := []string{rec.RequestID, rec.VirtualAccountName, rec.VirtualModelName, rec.RealAccountName, rec.RealModelName}
		hit := false
		for _, v := range fields {
			if strings.Contains(strings.ToLower(v), q) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// PendingCount returns the number of entries in the pending index (including
// stale ids until they are swept by ListPending or FlushOnce).
func (s *Service) PendingCount(ctx context.Context) (int64, error) {
	return s.rdb.ZCard(ctx, s.indexKey()).Result()
}

func (s *Service) GetPending(ctx context.Context, id string) (*domain.CacheRecord, error) {
	str, err := s.rdb.Get(ctx, s.itemKey(id)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var rec domain.CacheRecord
	if err := json.Unmarshal([]byte(str), &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// FlushOnce moves all pending Redis records to MySQL in batches. Records are
// written with INSERT IGNORE before being acknowledged in Redis, so a crash
// between the two steps cannot lose data. Concurrent callers are serialized.
func (s *Service) FlushOnce(ctx context.Context) (int, error) {
	s.flushMu.Lock()
	defer s.flushMu.Unlock()

	batch := s.Settings().BatchSize
	if batch < 1 || batch > MaxBatchSize {
		batch = DefaultBatchSize
	}
	total := 0
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		ids, err := s.rdb.ZRange(ctx, s.indexKey(), 0, int64(batch-1)).Result()
		if err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		keys := make([]string, len(ids))
		for i, id := range ids {
			keys[i] = s.itemKey(id)
		}
		vals, err := s.rdb.MGet(ctx, keys...).Result()
		if err != nil {
			return total, err
		}
		recs := make([]domain.CacheRecord, 0, len(ids))
		ackIDs := make([]interface{}, 0, len(ids))
		ackKeys := make([]string, 0, len(ids))
		for i, id := range ids {
			if vals[i] == nil {
				// Item expired or was removed; drop its stale index entry.
				ackIDs = append(ackIDs, id)
				continue
			}
			str, ok := vals[i].(string)
			if !ok {
				str = fmt.Sprint(vals[i])
			}
			var rec domain.CacheRecord
			if err := json.Unmarshal([]byte(str), &rec); err != nil {
				ackIDs = append(ackIDs, id)
				ackKeys = append(ackKeys, keys[i])
				continue
			}
			recs = append(recs, rec)
			ackIDs = append(ackIDs, id)
			ackKeys = append(ackKeys, keys[i])
		}
		if len(recs) > 0 {
			if err := s.store.InsertCacheRecords(ctx, recs); err != nil {
				return total, err
			}
			total += len(recs)
		}
		if len(ackIDs) > 0 {
			pipe := s.rdb.Pipeline()
			pipe.ZRem(ctx, s.indexKey(), ackIDs...)
			if len(ackKeys) > 0 {
				pipe.Del(ctx, ackKeys...)
			}
			if _, err := pipe.Exec(ctx); err != nil {
				return total, err
			}
		}
		if len(ids) < batch {
			return total, nil
		}
	}
}

// CleanupExpired removes persisted records older than the retention window.
// RetentionDays == 0 disables cleanup.
func (s *Service) CleanupExpired(ctx context.Context) (int64, error) {
	set := s.Settings()
	if set.RetentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().Add(-time.Duration(set.RetentionDays) * 24 * time.Hour)
	var total int64
	for i := 0; i < 100; i++ {
		n, err := s.store.DeleteExpiredCacheRecords(ctx, cutoff, 1000)
		if err != nil {
			return total, err
		}
		total += n
		if n < 1000 {
			break
		}
	}
	return total, nil
}
