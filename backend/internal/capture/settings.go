// Package capture implements the request/response cache archive: matching
// records are buffered in Redis with a TTL and periodically flushed to MySQL.
package capture

import (
	"strings"

	"eerouter/internal/domain"
)

const (
	SettingKey           = "cache_capture_settings"
	DefaultTTLSeconds    = 86400
	DefaultRetentionDays = 30
	DefaultFlushInterval = 30
	DefaultBatchSize     = 200
	DefaultMaxBodyBytes  = 262144
	DefaultQueueMaxItems = 10000
	MinTTLSeconds        = 60
	MaxTTLSeconds        = 30 * 24 * 3600
	MaxRetentionDays     = 3650
	MinFlushInterval     = 5
	MaxFlushInterval     = 3600
	MaxBatchSize         = 1000
	MinMaxBodyBytes      = 1024
	MaxMaxBodyBytes      = 5 * 1024 * 1024
	MaxKeywordRunes      = 200
)

// Settings controls which proxy traffic is captured and how long it lives.
type Settings struct {
	Enabled              bool    `json:"enabled"`
	TTLSeconds           int     `json:"ttl_seconds"`
	RetentionDays        int     `json:"retention_days"`
	FlushIntervalSeconds int     `json:"flush_interval_seconds"`
	BatchSize            int     `json:"batch_size"`
	OnlySuccessful       bool    `json:"only_successful"`
	CaptureRequest       bool    `json:"capture_request"`
	CaptureResponse      bool    `json:"capture_response"`
	VirtualAccountIDs    []int64 `json:"virtual_account_ids"`
	VirtualModelIDs      []int64 `json:"virtual_model_ids"`
	Keyword              string  `json:"keyword"`
	MinTotalTokens       int     `json:"min_total_tokens"`
	MaxTotalTokens       int     `json:"max_total_tokens"`
	MaxBodyBytes         int     `json:"max_body_bytes"`
	QueueMaxItems        int     `json:"queue_max_items"`
	UpdatedAt            string  `json:"updated_at,omitempty"`
}

func DefaultSettings() Settings {
	return Settings{
		Enabled:              true,
		TTLSeconds:           DefaultTTLSeconds,
		RetentionDays:        DefaultRetentionDays,
		FlushIntervalSeconds: DefaultFlushInterval,
		BatchSize:            DefaultBatchSize,
		OnlySuccessful:       false,
		CaptureRequest:       true,
		CaptureResponse:      true,
		VirtualAccountIDs:    []int64{},
		VirtualModelIDs:      []int64{},
		MinTotalTokens:       0,
		MaxTotalTokens:       0,
		MaxBodyBytes:         DefaultMaxBodyBytes,
		QueueMaxItems:        DefaultQueueMaxItems,
	}
}

// Normalize fills defaults for omitted fields and deduplicates id lists.
func (s *Settings) Normalize() {
	if s.TTLSeconds == 0 {
		s.TTLSeconds = DefaultTTLSeconds
	}
	if s.FlushIntervalSeconds == 0 {
		s.FlushIntervalSeconds = DefaultFlushInterval
	}
	if s.BatchSize == 0 {
		s.BatchSize = DefaultBatchSize
	}
	if s.MaxBodyBytes == 0 {
		s.MaxBodyBytes = DefaultMaxBodyBytes
	}
	if s.QueueMaxItems == 0 {
		s.QueueMaxItems = DefaultQueueMaxItems
	}
	// RetentionDays == 0 is meaningful ("keep forever"), so it is not defaulted here;
	// DefaultSettings sets 30 explicitly.
	s.Keyword = strings.TrimSpace(s.Keyword)
	s.VirtualAccountIDs = dedupeIDs(s.VirtualAccountIDs)
	s.VirtualModelIDs = dedupeIDs(s.VirtualModelIDs)
}

func dedupeIDs(in []int64) []int64 {
	out := make([]int64, 0, len(in))
	seen := make(map[int64]bool, len(in))
	for _, id := range in {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// Validate returns a user-facing validation error for out-of-range settings.
func (s Settings) Validate() error {
	if s.TTLSeconds < MinTTLSeconds || s.TTLSeconds > MaxTTLSeconds {
		return domain.Invalid("settings.ttlRange", MinTTLSeconds, MaxTTLSeconds)
	}
	if s.RetentionDays < 0 || s.RetentionDays > MaxRetentionDays {
		return domain.Invalid("settings.retentionRange", MaxRetentionDays)
	}
	if s.FlushIntervalSeconds < MinFlushInterval || s.FlushIntervalSeconds > MaxFlushInterval {
		return domain.Invalid("settings.intervalRange", MinFlushInterval, MaxFlushInterval)
	}
	if s.BatchSize < 1 || s.BatchSize > MaxBatchSize {
		return domain.Invalid("settings.batchRange", MaxBatchSize)
	}
	if s.MaxBodyBytes < MinMaxBodyBytes || s.MaxBodyBytes > MaxMaxBodyBytes {
		return domain.Invalid("settings.bodyRange", MinMaxBodyBytes, MaxMaxBodyBytes)
	}
	if s.QueueMaxItems < 100 || s.QueueMaxItems > 200000 {
		return domain.Invalid("settings.queueRange")
	}
	if s.MinTotalTokens < 0 || s.MaxTotalTokens < 0 {
		return domain.Invalid("settings.tokensNegative")
	}
	if s.MaxTotalTokens > 0 && s.MinTotalTokens > s.MaxTotalTokens {
		return domain.Invalid("settings.tokenOrder")
	}
	if len([]rune(s.Keyword)) > MaxKeywordRunes {
		return domain.Invalid("settings.keywordTooLong", MaxKeywordRunes)
	}
	if s.Enabled && !s.CaptureRequest && !s.CaptureResponse {
		return domain.Invalid("settings.needOneCapture")
	}
	if len(s.VirtualAccountIDs) > 200 || len(s.VirtualModelIDs) > 500 {
		return domain.Invalid("settings.tooManyFilters")
	}
	return nil
}

// Matches reports whether a record passes the configured capture filters.
func (s Settings) Matches(rec *domain.CacheRecord) bool {
	if !s.Enabled {
		return false
	}
	if s.OnlySuccessful && !rec.Success {
		return false
	}
	if len(s.VirtualAccountIDs) > 0 && !containsID(s.VirtualAccountIDs, rec.VirtualAccountID) {
		return false
	}
	if len(s.VirtualModelIDs) > 0 && !containsID(s.VirtualModelIDs, rec.VirtualModelID) {
		return false
	}
	if s.MinTotalTokens > 0 && rec.TotalTokens < s.MinTotalTokens {
		return false
	}
	if s.MaxTotalTokens > 0 && rec.TotalTokens > s.MaxTotalTokens {
		return false
	}
	if s.Keyword != "" {
		kw := strings.ToLower(s.Keyword)
		if !strings.Contains(strings.ToLower(rec.RequestBody), kw) && !strings.Contains(strings.ToLower(rec.ResponseBody), kw) {
			return false
		}
	}
	return true
}

func containsID(ids []int64, id int64) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
