// Package domain contains the core entities and shared validation rules.
package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"eerouter/internal/i18n"
)

const (
	DefaultContextWindow   = 1000000
	DefaultMaxOutputTokens = 128000

	ProtocolOpenAI    = "openai"
	ProtocolAnthropic = "anthropic"

	StrategyPriority     = "priority"
	StrategyWeighted     = "weighted"
	StrategyRoundRobin   = "round_robin"
	StrategyLeastLatency = "least_latency"

	RoutingModePreset = "preset"
	RoutingModeRules  = "rules"
)

// modelIDRe allows letters, digits and common model-id punctuation, never CJK
// or whitespace. It matches both virtual and real model identifiers.
var modelIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,190}$`)

// apiKeyRe matches the eeRouter virtual key format: ee- followed by 32
// alphanumeric characters.
var apiKeyRe = regexp.MustCompile(`^ee-[A-Za-z0-9]{32}$`)

func ValidModelID(s string) bool { return modelIDRe.MatchString(s) }
func ValidAPIKey(s string) bool  { return apiKeyRe.MatchString(s) }

func ValidStrategy(s string) bool {
	switch s {
	case StrategyPriority, StrategyWeighted, StrategyRoundRobin, StrategyLeastLatency:
		return true
	}
	return false
}

func ValidRoutingMode(s string) bool {
	return s == RoutingModePreset || s == RoutingModeRules
}

type VirtualAccount struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	APIKey      string    `json:"api_key"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	ModelCount  int       `json:"model_count"`
	TotalTokens int64     `json:"total_tokens"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RealAccount struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	APIKey           string    `json:"api_key"`
	OpenAIBaseURL    string    `json:"openai_base_url"`
	OpenAIEnabled    bool      `json:"openai_enabled"`
	AnthropicBaseURL string    `json:"anthropic_base_url"`
	AnthropicEnabled bool      `json:"anthropic_enabled"`
	Description      string    `json:"description"`
	Enabled          bool      `json:"enabled"`
	ModelCount       int       `json:"model_count"`
	TotalTokens      int64     `json:"total_tokens"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type RealModel struct {
	ID              int64     `json:"id"`
	RealAccountID   int64     `json:"real_account_id"`
	AccountName     string    `json:"account_name"`
	ModelID         string    `json:"model_id"`
	ContextWindow   int64     `json:"context_window"`
	MaxOutputTokens int64     `json:"max_output_tokens"`
	Description     string    `json:"description"`
	Enabled         bool      `json:"enabled"`
	MappingCount    int       `json:"mapping_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// RoutingRule is one custom routing rule attached to a virtual model.
// Targets holds ordered virtual_model_targets IDs; every id must belong to
// the same virtual model.
type RoutingRule struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Condition string  `json:"condition"`
	Targets   []int64 `json:"targets"`
	Enabled   bool    `json:"enabled"`
}

type VirtualModel struct {
	ID                 int64         `json:"id"`
	VirtualAccountID   int64         `json:"virtual_account_id"`
	VirtualAccountName string        `json:"virtual_account_name"`
	ModelID            string        `json:"model_id"`
	ContextWindow      int64         `json:"context_window"`
	MaxOutputTokens    int64         `json:"max_output_tokens"`
	RoutingMode        string        `json:"routing_mode"`
	RoutingStrategy    string        `json:"routing_strategy"`
	RoutingRules       []RoutingRule `json:"routing_rules"`
	RuleFallback       bool          `json:"rule_fallback"`
	Description        string        `json:"description"`
	Enabled            bool          `json:"enabled"`
	TargetCount        int           `json:"target_count"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

// Target is a virtual-model -> real-model mapping joined with the real model
// and real account needed to execute it. Credentials are never serialized.
type Target struct {
	ID                 int64     `json:"id"`
	VirtualModelID     int64     `json:"virtual_model_id"`
	RealModelID        int64     `json:"real_model_id"`
	RealAccountID      int64     `json:"real_account_id"`
	RealAccountName    string    `json:"real_account_name"`
	RealAccountEnabled bool      `json:"real_account_enabled"`
	ModelID            string    `json:"model_id"`
	ContextWindow      int64     `json:"context_window"`
	MaxOutputTokens    int64     `json:"max_output_tokens"`
	RealModelEnabled   bool      `json:"real_model_enabled"`
	OpenAIEnabled      bool      `json:"openai_enabled"`
	AnthropicEnabled   bool      `json:"anthropic_enabled"`
	OpenAIBaseURL      string    `json:"-"`
	AnthropicBaseURL   string    `json:"-"`
	RealAccountAPIKey  string    `json:"-"`
	Priority           int       `json:"priority"`
	Weight             int       `json:"weight"`
	Enabled            bool      `json:"enabled"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// Supports reports whether this mapping can serve the given protocol.
func (t Target) Supports(protocol string) bool {
	switch protocol {
	case ProtocolOpenAI:
		return t.OpenAIEnabled && t.OpenAIBaseURL != ""
	case ProtocolAnthropic:
		return t.AnthropicEnabled && t.AnthropicBaseURL != ""
	}
	return false
}

// Usable reports whether the mapping and its real model/account are enabled.
func (t Target) Usable() bool {
	return t.Enabled && t.RealModelEnabled && t.RealAccountEnabled
}

type UsageRecord struct {
	ID                 int64     `json:"id"`
	RequestID          string    `json:"request_id"`
	VirtualAccountID   int64     `json:"virtual_account_id"`
	VirtualAccountName string    `json:"virtual_account_name"`
	VirtualModelID     int64     `json:"virtual_model_id"`
	VirtualModelName   string    `json:"virtual_model_name"`
	RealAccountID      int64     `json:"real_account_id"`
	RealAccountName    string    `json:"real_account_name"`
	RealModelID        int64     `json:"real_model_id"`
	RealModelName      string    `json:"real_model_name"`
	Protocol           string    `json:"protocol"`
	Success            bool      `json:"success"`
	StatusCode         int       `json:"status_code"`
	PromptTokens       int       `json:"prompt_tokens"`
	CompletionTokens   int       `json:"completion_tokens"`
	TotalTokens        int       `json:"total_tokens"`
	LatencyMs          int       `json:"latency_ms"`
	TTFTMs             int       `json:"ttft_ms"`
	AttemptCount       int       `json:"attempt_count"`
	ErrorMessage       string    `json:"error_message"`
	CreatedAt          time.Time `json:"created_at"`
}

type CacheRecord struct {
	ID                 string    `json:"id"`
	RequestID          string    `json:"request_id"`
	VirtualAccountID   int64     `json:"virtual_account_id"`
	VirtualAccountName string    `json:"virtual_account_name"`
	VirtualModelID     int64     `json:"virtual_model_id"`
	VirtualModelName   string    `json:"virtual_model_name"`
	RealAccountID      int64     `json:"real_account_id"`
	RealAccountName    string    `json:"real_account_name"`
	RealModelID        int64     `json:"real_model_id"`
	RealModelName      string    `json:"real_model_name"`
	Protocol           string    `json:"protocol"`
	Stream             bool      `json:"stream"`
	StatusCode         int       `json:"status_code"`
	Success            bool      `json:"success"`
	PromptTokens       int       `json:"prompt_tokens"`
	CompletionTokens   int       `json:"completion_tokens"`
	TotalTokens        int       `json:"total_tokens"`
	LatencyMs          int       `json:"latency_ms"`
	AttemptCount       int       `json:"attempt_count"`
	RequestBody        string    `json:"request_body"`
	ResponseBody       string    `json:"response_body"`
	RequestTruncated   bool      `json:"request_truncated"`
	ResponseTruncated  bool      `json:"response_truncated"`
	ErrorMessage       string    `json:"error_message"`
	CreatedAt          time.Time `json:"created_at"`
	Source             string    `json:"source,omitempty"`
}

// CacheRecordMeta is the list-view projection of a cache record without the
// potentially large request/response bodies.
type CacheRecordMeta struct {
	ID                 string    `json:"id"`
	RequestID          string    `json:"request_id"`
	VirtualAccountID   int64     `json:"virtual_account_id"`
	VirtualAccountName string    `json:"virtual_account_name"`
	VirtualModelID     int64     `json:"virtual_model_id"`
	VirtualModelName   string    `json:"virtual_model_name"`
	RealAccountID      int64     `json:"real_account_id"`
	RealAccountName    string    `json:"real_account_name"`
	RealModelID        int64     `json:"real_model_id"`
	RealModelName      string    `json:"real_model_name"`
	Protocol           string    `json:"protocol"`
	Stream             bool      `json:"stream"`
	StatusCode         int       `json:"status_code"`
	Success            bool      `json:"success"`
	PromptTokens       int       `json:"prompt_tokens"`
	CompletionTokens   int       `json:"completion_tokens"`
	TotalTokens        int       `json:"total_tokens"`
	LatencyMs          int       `json:"latency_ms"`
	AttemptCount       int       `json:"attempt_count"`
	RequestTruncated   bool      `json:"request_truncated"`
	ResponseTruncated  bool      `json:"response_truncated"`
	HasRequestBody     bool      `json:"has_request_body"`
	HasResponseBody    bool      `json:"has_response_body"`
	ErrorMessage       string    `json:"error_message"`
	CreatedAt          time.Time `json:"created_at"`
	Source             string    `json:"source,omitempty"`
}

func (r CacheRecord) Meta(source string) CacheRecordMeta {
	return CacheRecordMeta{
		ID: r.ID, RequestID: r.RequestID,
		VirtualAccountID: r.VirtualAccountID, VirtualAccountName: r.VirtualAccountName,
		VirtualModelID: r.VirtualModelID, VirtualModelName: r.VirtualModelName,
		RealAccountID: r.RealAccountID, RealAccountName: r.RealAccountName,
		RealModelID: r.RealModelID, RealModelName: r.RealModelName,
		Protocol: r.Protocol, Stream: r.Stream, StatusCode: r.StatusCode, Success: r.Success,
		PromptTokens: r.PromptTokens, CompletionTokens: r.CompletionTokens, TotalTokens: r.TotalTokens,
		LatencyMs: r.LatencyMs, AttemptCount: r.AttemptCount,
		RequestTruncated: r.RequestTruncated, ResponseTruncated: r.ResponseTruncated,
		HasRequestBody: r.RequestBody != "", HasResponseBody: r.ResponseBody != "",
		ErrorMessage: r.ErrorMessage, CreatedAt: r.CreatedAt, Source: source,
	}
}

// ValidationError marks input errors that should surface as HTTP 400.
// The message is stored as a translation key so the API layer can render it in
// the caller's preferred language.
type ValidationError struct {
	Key  string
	Args []any
}

func (e *ValidationError) Error() string { return i18n.T(i18n.En, e.Key, e.Args...) }

// I18nKey implements i18n.KeyedError.
func (e *ValidationError) I18nKey() (string, []any) { return e.Key, e.Args }

func Invalid(key string, args ...any) error {
	return &ValidationError{Key: key, Args: args}
}

// IsValidation reports whether err is a validation error.
func IsValidation(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

// CleanText trims spaces and collapses a string for names/descriptions.
func CleanText(s string) string { return strings.TrimSpace(s) }

// ValidateName checks an account or rule name.
func ValidateName(fieldKey, s string) error {
	if s == "" {
		return Invalid("validation.empty", i18n.Key(fieldKey))
	}
	if len([]rune(s)) > 120 {
		return Invalid("validation.nameTooLong", i18n.Key(fieldKey))
	}
	return nil
}

// ValidateModelID checks a virtual or real model id.
func ValidateModelID(fieldKey, s string) error {
	if s == "" {
		return Invalid("validation.empty", i18n.Key(fieldKey))
	}
	if !ValidModelID(s) {
		return Invalid("validation.modelIdInvalid", i18n.Key(fieldKey))
	}
	return nil
}

// ValidateLimits checks context window and max output tokens.
func ValidateLimits(contextWindow, maxOutput int64) error {
	if contextWindow <= 0 {
		return Invalid("validation.contextPositive")
	}
	if maxOutput <= 0 {
		return Invalid("validation.maxOutputPositive")
	}
	if contextWindow > 2_000_000_000 || maxOutput > 2_000_000_000 {
		return Invalid("validation.tokensTooLarge")
	}
	if maxOutput > contextWindow {
		return Invalid("validation.maxOutputTooLarge")
	}
	return nil
}
