package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"eerouter/internal/domain"
)

// writeJSONError emits an error in the native shape of the requested protocol.
func writeJSONError(w http.ResponseWriter, protocol string, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if protocol == domain.ProtocolAnthropic {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"type": "error",
			"error": map[string]any{
				"type":    anthropicErrorType(status, code),
				"message": message,
			},
		})
		return
	}
	errType := "invalid_request_error"
	if status >= 500 {
		errType = "server_error"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"message": message,
			"type":    errType,
			"param":   nil,
			"code":    code,
		},
	})
}

func anthropicErrorType(status int, code string) string {
	switch status {
	case http.StatusUnauthorized:
		return "authentication_error"
	case http.StatusForbidden:
		return "permission_error"
	case http.StatusNotFound:
		return "not_found_error"
	case http.StatusRequestEntityTooLarge:
		return "request_too_large"
	case http.StatusTooManyRequests:
		return "rate_limit_error"
	case 529:
		return "overloaded_error"
	}
	if status >= 500 {
		return "api_error"
	}
	return "invalid_request_error"
}

// isFailoverStatus reports upstream statuses that should move on to the next
// mapping. 400/413/422 are request-shaped errors and are returned as-is.
func isFailoverStatus(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusRequestTimeout,
		http.StatusConflict, http.StatusTooEarly, http.StatusTooManyRequests:
		return true
	}
	return status >= 500
}

// upstreamErrorMessage extracts a concise message from an upstream error body.
func upstreamErrorMessage(body []byte, status int) string {
	var parsed struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if len(parsed.Error) > 0 {
			var e struct {
				Message string `json:"message"`
			}
			if json.Unmarshal(parsed.Error, &e) == nil && e.Message != "" {
				return truncateRunes(e.Message, 300)
			}
			var s string
			if json.Unmarshal(parsed.Error, &s) == nil && s != "" {
				return truncateRunes(s, 300)
			}
		}
		if parsed.Message != "" {
			return truncateRunes(parsed.Message, 300)
		}
	}
	text := strings.TrimSpace(string(body))
	if text != "" && utf8.ValidString(text) {
		return truncateRunes(text, 300)
	}
	return "Upstream returned HTTP " + http.StatusText(status)
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// truncateUTF8 cuts s to at most max bytes without splitting a UTF-8 rune.
func truncateUTF8(s string, max int) (string, bool) {
	if max <= 0 {
		return "", s != ""
	}
	if len(s) <= max {
		return s, false
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}
