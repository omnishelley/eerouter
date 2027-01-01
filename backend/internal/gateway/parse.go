package gateway

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"strings"

	"eerouter/internal/domain"
	"eerouter/internal/i18n"
	"eerouter/internal/routing"
)

// reqInfo is the parsed view of a client request body. top keeps every field as
// raw JSON so unknown provider parameters survive untouched.
type reqInfo struct {
	raw    []byte
	top    map[string]json.RawMessage
	model  string
	stream bool
}

func parseRequest(body []byte) (*reqInfo, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, i18n.E("gw.emptyBody")
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil || top == nil {
		return nil, i18n.E("gw.invalidJSON")
	}
	var model string
	if raw, ok := top["model"]; !ok || json.Unmarshal(raw, &model) != nil || strings.TrimSpace(model) == "" {
		return nil, i18n.E("gw.missingModel")
	}
	var stream bool
	if raw, ok := top["stream"]; ok {
		_ = json.Unmarshal(raw, &stream)
	}
	return &reqInfo{raw: body, top: top, model: strings.TrimSpace(model), stream: stream}, nil
}

// rewriteBody produces the JSON sent upstream: the model field is replaced by
// the real model id and, for streaming OpenAI requests, stream_options
// include_usage is forced on so token usage can be measured. Other fields are
// preserved verbatim.
func rewriteBody(info *reqInfo, protocol, realModel string) ([]byte, error) {
	top := make(map[string]json.RawMessage, len(info.top)+1)
	for k, v := range info.top {
		top[k] = v
	}
	m, err := json.Marshal(realModel)
	if err != nil {
		return nil, err
	}
	top["model"] = m
	if protocol == domain.ProtocolOpenAI && info.stream {
		so := map[string]json.RawMessage{}
		if raw, ok := top["stream_options"]; ok {
			_ = json.Unmarshal(raw, &so)
		}
		if so == nil {
			so = map[string]json.RawMessage{}
		}
		so["include_usage"] = json.RawMessage("true")
		raw, err := json.Marshal(so)
		if err != nil {
			return nil, err
		}
		top["stream_options"] = raw
	}
	return json.Marshal(top)
}

// EstimateTokens is a tokenizer-free heuristic used only for routing context
// thresholds and as a last-resort fallback when an upstream omits usage.
// ASCII averages ~4 chars/token, non-ASCII (e.g. CJK) ~1.33 chars/token.
func EstimateTokens(s string) int {
	if s == "" {
		return 0
	}
	return int(math.Ceil(estimateRuneCost(s)))
}

func estimateRuneCost(s string) float64 {
	cost := 0.0
	for _, r := range s {
		if r < 128 {
			cost += 0.25
		} else {
			cost += 0.75
		}
	}
	return cost
}

type contentStats struct {
	tokens float64
	images int
}

// walkContent estimates tokens from textual content and counts image parts,
// skipping URLs and inline base64 data.
func (s *contentStats) walk(v any) {
	switch x := v.(type) {
	case string:
		s.tokens += estimateRuneCost(x)
	case []any:
		for _, e := range x {
			s.walk(e)
		}
	case map[string]any:
		if t, _ := x["type"].(string); t == "image" || t == "image_url" || t == "input_image" {
			s.images++
			return
		}
		for k, e := range x {
			if k == "type" || k == "data" || k == "url" || k == "image_url" || k == "media_type" {
				continue
			}
			s.walk(e)
		}
	}
}

func walkRaw(stats *contentStats, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	var v any
	if json.Unmarshal(raw, &v) == nil {
		stats.walk(v)
	}
}

// ExtractContext builds the routing context for a parsed request.
func ExtractContext(protocol string, top map[string]json.RawMessage, virtualModelID string, hdr http.Header) routing.Context {
	rc := routing.Context{
		Protocol: protocol,
		Model:    virtualModelID,
		Headers:  make(map[string]string, len(hdr)),
	}
	for k, vals := range hdr {
		if len(vals) > 0 {
			rc.Headers[strings.ToLower(k)] = vals[0]
		}
	}
	if raw, ok := top["stream"]; ok {
		_ = json.Unmarshal(raw, &rc.Stream)
	}
	stats := &contentStats{}
	walkRaw(stats, top["messages"])
	walkRaw(stats, top["system"])
	if raw, ok := top["tools"]; ok {
		var tools []json.RawMessage
		if json.Unmarshal(raw, &tools) == nil && len(tools) > 0 {
			rc.HasTools = true
			walkRaw(stats, raw)
		}
	}
	rc.Tokens = int(math.Ceil(stats.tokens)) + stats.images*1000
	rc.HasImages = stats.images > 0

	var msgs []json.RawMessage
	if raw, ok := top["messages"]; ok && json.Unmarshal(raw, &msgs) == nil {
		rc.MessageCount = len(msgs)
	}
	var maxOutA, maxOutB int
	if raw, ok := top["max_completion_tokens"]; ok {
		_ = json.Unmarshal(raw, &maxOutA)
	}
	if raw, ok := top["max_tokens"]; ok {
		_ = json.Unmarshal(raw, &maxOutB)
	}
	if maxOutA > 0 {
		rc.MaxOutputTokens = maxOutA
	} else if maxOutB > 0 {
		rc.MaxOutputTokens = maxOutB
	}

	var user string
	if protocol == domain.ProtocolAnthropic {
		var meta struct {
			UserID string `json:"user_id"`
		}
		if raw, ok := top["metadata"]; ok && json.Unmarshal(raw, &meta) == nil {
			user = meta.UserID
		}
	}
	if user == "" {
		if raw, ok := top["user"]; ok {
			_ = json.Unmarshal(raw, &user)
		}
	}
	rc.User = user
	return rc
}

// Usage ---------------------------------------------------------------------

type Usage struct {
	PromptTokens     int  `json:"prompt_tokens"`
	CompletionTokens int  `json:"completion_tokens"`
	TotalTokens      int  `json:"total_tokens"`
	Present          bool `json:"-"`
}

func (u *Usage) finalize(estPrompt, estCompletion int) {
	if u.PromptTokens < 0 {
		u.PromptTokens = 0
	}
	if u.CompletionTokens < 0 {
		u.CompletionTokens = 0
	}
	if !u.Present {
		u.PromptTokens, u.CompletionTokens = estPrompt, estCompletion
	} else {
		if u.PromptTokens == 0 {
			u.PromptTokens = estPrompt
		}
		if u.CompletionTokens == 0 {
			u.CompletionTokens = estCompletion
		}
	}
	u.TotalTokens = u.PromptTokens + u.CompletionTokens
}

type openAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type anthropicUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

func (a anthropicUsage) prompt() int {
	return a.InputTokens + a.CacheCreationInputTokens + a.CacheReadInputTokens
}

// ParseJSONUsage extracts token usage from a non-streaming OpenAI or Anthropic
// response body. The booleans report whether a usage object was present.
func ParseJSONUsage(protocol string, body []byte) Usage {
	if protocol == domain.ProtocolAnthropic {
		var r struct {
			Usage *anthropicUsage `json:"usage"`
		}
		if json.Unmarshal(body, &r) == nil && r.Usage != nil {
			return Usage{PromptTokens: r.Usage.prompt(), CompletionTokens: r.Usage.OutputTokens, Present: true}
		}
		return Usage{}
	}
	var r struct {
		Usage *openAIUsage `json:"usage"`
	}
	if json.Unmarshal(body, &r) == nil && r.Usage != nil {
		return Usage{PromptTokens: r.Usage.PromptTokens, CompletionTokens: r.Usage.CompletionTokens, Present: true}
	}
	return Usage{}
}

// FinalizeUsage fills missing usage values with estimates and computes totals.
func FinalizeUsage(protocol string, body []byte, estPrompt int) Usage {
	u := ParseJSONUsage(protocol, body)
	u.finalize(estPrompt, EstimateTokens(string(body)))
	return u
}

// StreamUsageParser incrementally parses SSE chunks from either protocol and
// measures usage, including an estimated fallback when the upstream omits it.
type StreamUsageParser struct {
	protocol  string
	estPrompt int
	lineBuf   []byte

	openAI     openAIUsage
	openAISeen bool

	anthPrompt int
	anthOutput int
	anthSeen   bool

	textCost float64
}

func NewStreamUsageParser(protocol string, estPrompt int) *StreamUsageParser {
	return &StreamUsageParser{protocol: protocol, estPrompt: estPrompt}
}

func (p *StreamUsageParser) Feed(chunk []byte) {
	p.lineBuf = append(p.lineBuf, chunk...)
	for {
		i := bytes.IndexByte(p.lineBuf, '\n')
		if i < 0 {
			break
		}
		p.processLine(p.lineBuf[:i])
		p.lineBuf = p.lineBuf[i+1:]
	}
	// Guard against an upstream that never emits newlines.
	if len(p.lineBuf) > 1<<20 {
		p.lineBuf = p.lineBuf[:0]
	}
}

func (p *StreamUsageParser) processLine(line []byte) {
	line = bytes.TrimSpace(bytes.TrimSuffix(line, []byte("\r")))
	if !bytes.HasPrefix(line, []byte("data:")) {
		return
	}
	data := bytes.TrimSpace(line[len("data:"):])
	if len(data) == 0 || bytes.Equal(data, []byte("[DONE]")) {
		return
	}
	if p.protocol == domain.ProtocolAnthropic {
		p.processAnthropic(data)
		return
	}
	p.processOpenAI(data)
}

func (p *StreamUsageParser) addText(s string) {
	if s != "" {
		p.textCost += estimateRuneCost(s)
	}
}

func (p *StreamUsageParser) processOpenAI(data []byte) {
	var ch struct {
		Choices []struct {
			Delta struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
				ToolCalls        []struct {
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"delta"`
		} `json:"choices"`
		Usage *openAIUsage `json:"usage"`
	}
	if json.Unmarshal(data, &ch) != nil {
		return
	}
	if ch.Usage != nil {
		p.openAI = *ch.Usage
		p.openAISeen = true
	}
	for _, c := range ch.Choices {
		p.addText(c.Delta.Content)
		p.addText(c.Delta.ReasoningContent)
		for _, tc := range c.Delta.ToolCalls {
			p.addText(tc.Function.Name)
			p.addText(tc.Function.Arguments)
		}
	}
}

func (p *StreamUsageParser) processAnthropic(data []byte) {
	var ev struct {
		Type    string `json:"type"`
		Message *struct {
			Usage *anthropicUsage `json:"usage"`
		} `json:"message"`
		Usage *struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		Delta *struct {
			Text        string `json:"text"`
			Thinking    string `json:"thinking"`
			PartialJSON string `json:"partial_json"`
		} `json:"delta"`
	}
	if json.Unmarshal(data, &ev) != nil {
		return
	}
	if ev.Message != nil && ev.Message.Usage != nil {
		p.anthPrompt = ev.Message.Usage.prompt()
		if ev.Message.Usage.OutputTokens > 0 {
			p.anthOutput = ev.Message.Usage.OutputTokens
		}
		p.anthSeen = true
	}
	if ev.Usage != nil {
		if ev.Usage.OutputTokens > 0 {
			p.anthOutput = ev.Usage.OutputTokens
		}
		if ev.Usage.InputTokens > 0 && p.anthPrompt == 0 {
			p.anthPrompt = ev.Usage.InputTokens
		}
		p.anthSeen = true
	}
	if ev.Delta != nil {
		p.addText(ev.Delta.Text)
		p.addText(ev.Delta.Thinking)
		p.addText(ev.Delta.PartialJSON)
	}
}

// Result finalizes and returns the measured usage. Call after the stream ends.
func (p *StreamUsageParser) Result() Usage {
	if len(p.lineBuf) > 0 {
		p.processLine(p.lineBuf)
		p.lineBuf = nil
	}
	var u Usage
	estCompletion := int(math.Ceil(p.textCost))
	if p.protocol == domain.ProtocolAnthropic {
		if p.anthSeen {
			u = Usage{PromptTokens: p.anthPrompt, CompletionTokens: p.anthOutput, Present: true}
		}
	} else if p.openAISeen {
		u = Usage{PromptTokens: p.openAI.PromptTokens, CompletionTokens: p.openAI.CompletionTokens, Present: true}
	}
	u.finalize(p.estPrompt, estCompletion)
	return u
}
