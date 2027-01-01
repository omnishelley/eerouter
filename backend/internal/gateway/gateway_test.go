package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"eerouter/internal/domain"
)

func TestRewriteBodyOpenAIStream(t *testing.T) {
	body := []byte(`{"model":"virt-model","stream":true,"messages":[{"role":"user","content":"hi"}],"temperature":0.3,"custom_field":{"a":1}}`)
	info, err := parseRequest(body)
	if err != nil {
		t.Fatal(err)
	}
	out, err := rewriteBody(info, domain.ProtocolOpenAI, "real-model-x")
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(out, &top); err != nil {
		t.Fatal(err)
	}
	if string(top["model"]) != `"real-model-x"` {
		t.Errorf("model not rewritten: %s", top["model"])
	}
	var so map[string]any
	if err := json.Unmarshal(top["stream_options"], &so); err != nil || so["include_usage"] != true {
		t.Errorf("stream_options.include_usage not forced: %s (%v)", top["stream_options"], err)
	}
	if string(top["temperature"]) != "0.3" || string(top["custom_field"]) != `{"a":1}` {
		t.Errorf("fields not preserved: %s %s", top["temperature"], top["custom_field"])
	}
	// Existing stream_options keys are preserved.
	info2, _ := parseRequest([]byte(`{"model":"m","stream":true,"stream_options":{"foo":"bar"}}`))
	out2, _ := rewriteBody(info2, domain.ProtocolOpenAI, "r")
	var top2 map[string]json.RawMessage
	_ = json.Unmarshal(out2, &top2)
	var so2 map[string]any
	_ = json.Unmarshal(top2["stream_options"], &so2)
	if so2["foo"] != "bar" || so2["include_usage"] != true {
		t.Errorf("existing stream_options lost: %s", top2["stream_options"])
	}
	// Non-stream and Anthropic never add stream_options.
	info3, _ := parseRequest([]byte(`{"model":"m","max_tokens":10,"messages":[]}`))
	out3, _ := rewriteBody(info3, domain.ProtocolAnthropic, "claude-real")
	var top3 map[string]json.RawMessage
	_ = json.Unmarshal(out3, &top3)
	if _, exists := top3["stream_options"]; exists {
		t.Errorf("stream_options must not be added for non-stream/anthropic")
	}
	if string(top3["model"]) != `"claude-real"` {
		t.Errorf("model not rewritten: %s", top3["model"])
	}
	// Original request map must not be mutated.
	outAgain, _ := rewriteBody(info, domain.ProtocolOpenAI, "another-real")
	var topAgain map[string]json.RawMessage
	_ = json.Unmarshal(outAgain, &topAgain)
	if string(topAgain["model"]) != `"another-real"` {
		t.Errorf("rewrite mutated parsed request: %s", topAgain["model"])
	}
}

func TestParseRequestErrors(t *testing.T) {
	for _, body := range []string{``, `not json`, `[]`, `{}`, `{"model":""}`, `{"model":123}`} {
		if _, err := parseRequest([]byte(body)); err == nil {
			t.Errorf("parseRequest(%q) should fail", body)
		}
	}
}

func TestExtractContextOpenAI(t *testing.T) {
	body := `{"model":"v","stream":true,"max_completion_tokens":2048,"user":"u-1",
		"messages":[{"role":"system","content":"You are helpful."},{"role":"user","content":[{"type":"text","text":"描述一下这张图"},{"type":"image_url","image_url":{"url":"data:image/png;base64,AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}}]}],
		"tools":[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object"}}}]}`
	info, err := parseRequest([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	hdr := http.Header{}
	hdr.Set("X-Tier", "gold")
	hdr.Set("Authorization", "Bearer ee-secret")
	rc := ExtractContext(domain.ProtocolOpenAI, info.top, "virt", hdr)
	if !rc.Stream || !rc.HasTools || !rc.HasImages || rc.MessageCount != 2 || rc.MaxOutputTokens != 2048 || rc.User != "u-1" {
		t.Fatalf("unexpected context: %+v", rc)
	}
	if rc.Protocol != domain.ProtocolOpenAI || rc.Model != "virt" || rc.Headers["x-tier"] != "gold" {
		t.Fatalf("unexpected context fields: %+v", rc)
	}
	// base64 image data must not inflate the token estimate
	if rc.Tokens < 1000 || rc.Tokens > 1500 {
		t.Errorf("token estimate with one image = %d, want ~1000-1500 (not counting base64)", rc.Tokens)
	}
	// Text-only request should be far smaller.
	info2, _ := parseRequest([]byte(`{"model":"v","messages":[{"role":"user","content":"hello world"}]}`))
	rc2 := ExtractContext(domain.ProtocolOpenAI, info2.top, "virt", http.Header{})
	if rc2.HasImages || rc2.HasTools || rc2.Tokens <= 0 || rc2.Tokens >= 100 {
		t.Errorf("unexpected text context: %+v", rc2)
	}
}

func TestExtractContextAnthropic(t *testing.T) {
	body := `{"model":"v","stream":false,"max_tokens":4096,"system":[{"type":"text","text":"System prompt"}],
		"metadata":{"user_id":"user-42"},
		"messages":[{"role":"user","content":[{"type":"text","text":"你好"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"BBBBBBBBBBBBBBBBBBBBBBBBBBBB"}}]}]}`
	info, _ := parseRequest([]byte(body))
	rc := ExtractContext(domain.ProtocolAnthropic, info.top, "v", http.Header{})
	if rc.Protocol != domain.ProtocolAnthropic || rc.MaxOutputTokens != 4096 || rc.User != "user-42" {
		t.Fatalf("unexpected context: %+v", rc)
	}
	if !rc.HasImages || rc.HasTools || rc.MessageCount != 1 {
		t.Fatalf("unexpected flags: %+v", rc)
	}
	if rc.Tokens < 1000 || rc.Tokens > 1200 {
		t.Errorf("token estimate = %d, want ~1000-1200", rc.Tokens)
	}
}

func TestUpstreamURL(t *testing.T) {
	cases := []struct {
		target domain.Target
		proto  string
		want   string
		bad    bool
	}{
		{domain.Target{OpenAIBaseURL: "https://api.openai.com/v1"}, domain.ProtocolOpenAI, "https://api.openai.com/v1/chat/completions", false},
		{domain.Target{OpenAIBaseURL: "https://x.example/v1/"}, domain.ProtocolOpenAI, "https://x.example/v1/chat/completions", false},
		{domain.Target{OpenAIBaseURL: ""}, domain.ProtocolOpenAI, "", true},
		{domain.Target{AnthropicBaseURL: "https://api.anthropic.com"}, domain.ProtocolAnthropic, "https://api.anthropic.com/v1/messages", false},
		{domain.Target{AnthropicBaseURL: "https://api.anthropic.com/"}, domain.ProtocolAnthropic, "https://api.anthropic.com/v1/messages", false},
		{domain.Target{AnthropicBaseURL: "https://proxy.example/anthropic/v1"}, domain.ProtocolAnthropic, "https://proxy.example/anthropic/v1/messages", false},
		{domain.Target{AnthropicBaseURL: ""}, domain.ProtocolAnthropic, "", true},
		{domain.Target{}, "gemini", "", true},
	}
	for _, tc := range cases {
		got, err := UpstreamURL(tc.target, tc.proto)
		if tc.bad {
			if err == nil {
				t.Errorf("UpstreamURL(%+v, %s) expected error, got %q", tc.target, tc.proto, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("UpstreamURL(%+v, %s) = %q, %v; want %q", tc.target, tc.proto, got, err, tc.want)
		}
	}
}

func TestParseJSONUsage(t *testing.T) {
	oa := FinalizeUsage(domain.ProtocolOpenAI, []byte(`{"id":"x","usage":{"prompt_tokens":11,"completion_tokens":7,"total_tokens":18}}`), 999)
	if !oa.Present || oa.PromptTokens != 11 || oa.CompletionTokens != 7 || oa.TotalTokens != 18 {
		t.Errorf("openai usage = %+v", oa)
	}
	anth := FinalizeUsage(domain.ProtocolAnthropic, []byte(`{"usage":{"input_tokens":10,"output_tokens":20,"cache_creation_input_tokens":5,"cache_read_input_tokens":100}}`), 999)
	if !anth.Present || anth.PromptTokens != 115 || anth.CompletionTokens != 20 || anth.TotalTokens != 135 {
		t.Errorf("anthropic usage = %+v", anth)
	}
	missing := FinalizeUsage(domain.ProtocolOpenAI, []byte(`{"choices":[{"message":{"content":"hello world"}}]}`), 50)
	if missing.Present || missing.PromptTokens != 50 || missing.CompletionTokens == 0 || missing.TotalTokens != 50+missing.CompletionTokens {
		t.Errorf("fallback usage = %+v", missing)
	}
	// Present usage with zero prompt falls back to estimate, total is always recomputed.
	zero := Usage{PromptTokens: 0, CompletionTokens: 3, TotalTokens: 999, Present: true}
	zero.finalize(42, 99)
	if zero.PromptTokens != 42 || zero.TotalTokens != 45 {
		t.Errorf("finalize zero prompt = %+v", zero)
	}
}

func TestStreamUsageParserOpenAI(t *testing.T) {
	p := NewStreamUsageParser(domain.ProtocolOpenAI, 123)
	sse := "data: {\"choices\":[{\"delta\":{\"role\":\"assistant\",\"content\":\"Hello\"}}],\"usage\":null}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\" world\"}}],\"usage\":null}\n\n" +
		"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":15,\"completion_tokens\":4,\"total_tokens\":19}}\n\n" +
		"data: [DONE]\n\n"
	// Feed in awkward 7-byte chunks to exercise line buffering.
	for i := 0; i < len(sse); i += 7 {
		end := i + 7
		if end > len(sse) {
			end = len(sse)
		}
		p.Feed([]byte(sse[i:end]))
	}
	u := p.Result()
	if !u.Present || u.PromptTokens != 15 || u.CompletionTokens != 4 || u.TotalTokens != 19 {
		t.Fatalf("openai stream usage = %+v", u)
	}
}

func TestStreamUsageParserOpenAIFallback(t *testing.T) {
	p := NewStreamUsageParser(domain.ProtocolOpenAI, 50)
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"Hello there, this is a test response.\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]" // no trailing newline
	p.Feed([]byte(sse))
	u := p.Result()
	if u.Present || u.PromptTokens != 50 || u.CompletionTokens == 0 || u.TotalTokens != 50+u.CompletionTokens {
		t.Fatalf("fallback stream usage = %+v", u)
	}
}

func TestStreamUsageParserAnthropic(t *testing.T) {
	p := NewStreamUsageParser(domain.ProtocolAnthropic, 999)
	sse := strings.Join([]string{
		"event: message_start",
		`data: {"type":"message_start","message":{"id":"msg_1","usage":{"input_tokens":25,"cache_creation_input_tokens":10,"cache_read_input_tokens":100,"output_tokens":1}}}`,
		"",
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}`,
		"",
		"event: message_delta",
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":42}}`,
		"",
		"event: message_stop",
		`data: {"type":"message_stop"}`,
		"",
	}, "\n")
	p.Feed([]byte(sse))
	u := p.Result()
	if !u.Present || u.PromptTokens != 135 || u.CompletionTokens != 42 || u.TotalTokens != 177 {
		t.Fatalf("anthropic stream usage = %+v", u)
	}
	// Fallback when no usage events are present.
	p2 := NewStreamUsageParser(domain.ProtocolAnthropic, 30)
	p2.Feed([]byte("data: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"你好世界，这是一段测试文本\"}}\n\n"))
	u2 := p2.Result()
	if u2.Present || u2.PromptTokens != 30 || u2.CompletionTokens == 0 {
		t.Fatalf("anthropic fallback usage = %+v", u2)
	}
	// JSON containing an error event must not panic or report usage.
	p3 := NewStreamUsageParser(domain.ProtocolAnthropic, 30)
	p3.Feed([]byte("event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"busy\"}}\n\n"))
	if u3 := p3.Result(); u3.Present {
		t.Fatalf("error event should not be present usage: %+v", u3)
	}
}

func TestTruncateUTF8(t *testing.T) {
	s := "ab你好" // 2 + 6 bytes
	got, truncated := truncateUTF8(s, 5)
	if !truncated || got != "ab你" {
		t.Errorf("truncateUTF8 = %q, %v", got, truncated)
	}
	got, truncated = truncateUTF8(s, 8)
	if truncated || got != s {
		t.Errorf("no truncation expected: %q, %v", got, truncated)
	}
	got, truncated = truncateUTF8(s, 1)
	if !truncated || got != "a" {
		t.Errorf("truncate 1 = %q, %v", got, truncated)
	}
}

func TestEstimateTokens(t *testing.T) {
	if EstimateTokens("") != 0 {
		t.Error("empty should be 0")
	}
	en := EstimateTokens(strings.Repeat("a", 400))
	zh := EstimateTokens(strings.Repeat("你", 100))
	if en != 100 {
		t.Errorf("400 ascii chars = %d tokens, want 100", en)
	}
	if zh != 75 {
		t.Errorf("100 CJK chars = %d tokens, want 75", zh)
	}
}

func TestUpstreamErrorMessage(t *testing.T) {
	cases := []struct {
		body string
		want string
	}{
		{`{"error":{"message":"bad key","type":"auth"}}`, "bad key"},
		{`{"error":"plain error"}`, "plain error"},
		{`{"message":"top level"}`, "top level"},
		{`plain text body`, "plain text body"},
		{``, ""},
	}
	for _, tc := range cases {
		got := upstreamErrorMessage([]byte(tc.body), 500)
		if tc.want == "" {
			if got == "" {
				t.Errorf("empty body should produce fallback message")
			}
			continue
		}
		if got != tc.want {
			t.Errorf("upstreamErrorMessage(%q) = %q, want %q", tc.body, got, tc.want)
		}
	}
	if !isFailoverStatus(429) || !isFailoverStatus(500) || !isFailoverStatus(401) || !isFailoverStatus(404) {
		t.Error("expected failover statuses")
	}
	if isFailoverStatus(400) || isFailoverStatus(422) || isFailoverStatus(413) {
		t.Error("client errors must not failover")
	}
}
