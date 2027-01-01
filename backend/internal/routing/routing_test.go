package routing

import (
	"context"
	"errors"
	"testing"

	"eerouter/internal/domain"
)

func TestExprParseAndEval(t *testing.T) {
	ctx := Context{
		Tokens: 150000, MaxOutputTokens: 4096, Stream: true, HasTools: true, HasImages: false,
		MessageCount: 3, Protocol: "anthropic", User: "VIP-alice", Model: "claude-sonnet-4.5",
		Headers: map[string]string{"x-route": "fast", "x-tier": "pro"},
	}
	cases := []struct {
		src  string
		want bool
	}{
		{`tokens > 100000`, true},
		{`tokens > 100000 and stream`, true},
		{`tokens > 1000000 or has_images`, false},
		{`not has_images`, true},
		{`stream == true and has_tools == true`, true},
		{`message_count >= 3`, true},
		{`protocol == "anthropic" and model startsWith "claude"`, true},
		{`user contains "VIP"`, true},
		{`lower(user) == "vip-alice"`, true},
		{`startsWith(model, "gpt")`, false},
		{`contains(model, "sonnet")`, true},
		{`header("X-Route") == "fast"`, true},
		{`header("x-missing") == ""`, true},
		{`len(user) > 5`, true},
		{`(tokens > 1000 and not has_images) and max_output_tokens <= 8192`, true},
		{`protocol != "openai" || stream`, true},
		{`false or (stream and tokens >= 150000)`, true},
		{`tokens == 150000.0`, true},
		{`!has_images && !(tokens < 10)`, true},
	}
	for _, tc := range cases {
		expr, err := Parse(tc.src)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", tc.src, err)
		}
		got, err := expr.Eval(ctx)
		if err != nil {
			t.Fatalf("Eval(%q) error: %v", tc.src, err)
		}
		if got != tc.want {
			t.Errorf("Eval(%q) = %v, want %v", tc.src, got, tc.want)
		}
	}
}

func TestExprErrors(t *testing.T) {
	bad := []string{
		``, `   `, `tokens >`, `unknownVar > 1`, `unknownFunc(1)`, `tokens = 1`,
		`tokens > 1 and`, `(tokens > 1`, `header()`, `header("a", "b")`, `contains("a")`,
		`中文 > 1`, `tokens > 'abc'`, `stream > true`, `contains(tokens, "x")`,
	}
	for _, src := range bad {
		if _, err := Parse(src); err == nil {
			// Some expressions parse but fail at eval (type mismatch, non-bool). Both are invalid rules for preview.
			if e, perr := Parse(src); perr == nil {
				if _, eerr := e.Eval(Context{}); eerr == nil {
					t.Errorf("Parse/Eval(%q) unexpectedly succeeded", src)
				}
			}
		}
	}
	// A bare value parses but is not boolean at eval time.
	e, err := Parse(`tokens`)
	if err != nil {
		t.Fatalf("Parse(tokens): %v", err)
	}
	if _, err := e.Eval(Context{Tokens: 5}); err == nil {
		t.Fatal("expected non-boolean expression to fail Eval")
	}
	// Semantic type errors surface at eval.
	for _, src := range []string{`tokens > "x"`, `stream > 1`, `"abc" < "def"`} {
		e, err := Parse(src)
		if err != nil {
			t.Fatalf("Parse(%q): %v", src, err)
		}
		if _, err := e.Eval(Context{}); err == nil {
			t.Errorf("Eval(%q) should fail", src)
		}
	}
}

func mkTarget(id int64, acct string, priority, weight int, openai, anthropic bool) domain.Target {
	return domain.Target{
		ID: id, VirtualModelID: 7, RealModelID: 100 + id, RealAccountID: int64(len(acct)), RealAccountName: acct,
		ModelID: "real-" + acct, Priority: priority, Weight: weight, Enabled: true,
		RealModelEnabled: true, RealAccountEnabled: true,
		OpenAIEnabled: openai, AnthropicEnabled: anthropic,
		OpenAIBaseURL: "https://openai.example/v1", AnthropicBaseURL: "https://anthropic.example",
		RealAccountAPIKey: "real-key",
	}
}

type fakeRuntime struct {
	start    int
	peek     int
	lat      map[int64]float64
	rrCalled bool
	peeked   bool
}

func (f *fakeRuntime) RoundRobinStart(_ context.Context, _ string, n int) int {
	f.rrCalled = true
	return f.start % n
}
func (f *fakeRuntime) RoundRobinPeek(_ context.Context, _ string, n int) int {
	f.peeked = true
	return f.peek % n
}
func (f *fakeRuntime) Latency(_ context.Context, id int64) (float64, bool) {
	v, ok := f.lat[id]
	return v, ok
}

func ids(ts []domain.Target) []int64 {
	out := make([]int64, len(ts))
	for i, t := range ts {
		out[i] = t.ID
	}
	return out
}

func eqIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func vm(mode, strategy string) *domain.VirtualModel {
	return &domain.VirtualModel{ID: 7, ModelID: "virtual", RoutingMode: mode, RoutingStrategy: strategy, RuleFallback: true, Enabled: true}
}

func TestEnginePriorityAndProtocolFilter(t *testing.T) {
	e := NewEngine(nil)
	targets := []domain.Target{
		mkTarget(1, "a", 30, 1, true, true),
		mkTarget(2, "b", 10, 1, true, false),
		mkTarget(3, "c", 20, 1, true, true),
	}
	res, err := e.Order(context.Background(), vm("preset", "priority"), targets, Context{}, "openai", false)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(res.Candidates), []int64{2, 3, 1}; !eqIDs(got, want) {
		t.Fatalf("openai order = %v, want %v", got, want)
	}
	res, err = e.Order(context.Background(), vm("preset", "priority"), targets, Context{}, "anthropic", false)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(res.Candidates), []int64{3, 1}; !eqIDs(got, want) {
		t.Fatalf("anthropic order = %v, want %v", got, want)
	}
	// Disable mapping 3 and real model of 1: only 2 remains for openai, none for anthropic.
	targets[2].Enabled = false
	targets[0].RealModelEnabled = false
	res, err = e.Order(context.Background(), vm("preset", "priority"), targets, Context{}, "openai", false)
	if err != nil || !eqIDs(ids(res.Candidates), []int64{2}) {
		t.Fatalf("expected only target 2, got %v err=%v", ids(res.Candidates), err)
	}
	if _, err := e.Order(context.Background(), vm("preset", "priority"), targets, Context{}, "anthropic", false); !errors.Is(err, ErrNoCandidates) {
		t.Fatalf("expected ErrNoCandidates, got %v", err)
	}
}

func TestEngineWeighted(t *testing.T) {
	targets := []domain.Target{mkTarget(1, "a", 1, 1, true, true), mkTarget(2, "b", 2, 3, true, true)}
	// pick 0 out of total 4 => target 1 first; then only target 2 remains.
	e := NewEngine(nil)
	e.randIntn = func(n int) int {
		if n != 4 {
			t.Errorf("unexpected total weight %d", n)
		}
		return 0
	}
	res, err := e.Order(context.Background(), vm("preset", "weighted"), targets, Context{}, "openai", false)
	if err != nil || !eqIDs(ids(res.Candidates), []int64{1, 2}) {
		t.Fatalf("weighted pick 0 = %v, err=%v", ids(res.Candidates), err)
	}
	// pick 3 => target 2 (weight 3) first.
	calls := 0
	e.randIntn = func(n int) int {
		calls++
		if calls == 1 {
			return 3
		}
		return 0
	}
	res, _ = e.Order(context.Background(), vm("preset", "weighted"), targets, Context{}, "openai", false)
	if !eqIDs(ids(res.Candidates), []int64{2, 1}) {
		t.Fatalf("weighted pick 3 = %v", ids(res.Candidates))
	}
}

func TestEngineRoundRobin(t *testing.T) {
	targets := []domain.Target{mkTarget(3, "c", 1, 1, true, true), mkTarget(1, "a", 2, 1, true, true), mkTarget(2, "b", 3, 1, true, true)}
	rt := &fakeRuntime{start: 1, peek: 2}
	e := NewEngine(rt)
	res, _ := e.Order(context.Background(), vm("preset", "round_robin"), targets, Context{}, "openai", false)
	// Sorted by ID: [1,2,3], start 1 -> [2,3,1]
	if !eqIDs(ids(res.Candidates), []int64{2, 3, 1}) || !rt.rrCalled {
		t.Fatalf("round robin = %v called=%v", ids(res.Candidates), rt.rrCalled)
	}
	rt.rrCalled = false
	res, _ = e.Order(context.Background(), vm("preset", "round_robin"), targets, Context{}, "openai", true)
	if !eqIDs(ids(res.Candidates), []int64{3, 1, 2}) || rt.rrCalled || !rt.peeked {
		t.Fatalf("preview round robin = %v called=%v peeked=%v", ids(res.Candidates), rt.rrCalled, rt.peeked)
	}
}

func TestEngineLeastLatency(t *testing.T) {
	targets := []domain.Target{
		mkTarget(1, "a", 1, 1, true, true),
		mkTarget(2, "b", 2, 1, true, true),
		mkTarget(3, "c", 3, 1, true, true),
	}
	rt := &fakeRuntime{lat: map[int64]float64{1: 900, 2: 120}}
	e := NewEngine(rt)
	res, _ := e.Order(context.Background(), vm("preset", "least_latency"), targets, Context{}, "openai", false)
	// target 3 has no latency yet -> probed first, then lowest known (2:120), then 1:900.
	if !eqIDs(ids(res.Candidates), []int64{3, 2, 1}) {
		t.Fatalf("least latency = %v", ids(res.Candidates))
	}
	rt.lat[3] = 5
	res, _ = e.Order(context.Background(), vm("preset", "least_latency"), targets, Context{}, "openai", false)
	if !eqIDs(ids(res.Candidates), []int64{3, 2, 1}) {
		t.Fatalf("least latency after probe = %v", ids(res.Candidates))
	}
}

func TestEngineRules(t *testing.T) {
	targets := []domain.Target{
		mkTarget(1, "a", 10, 1, true, true),
		mkTarget(2, "b", 20, 1, true, true),
		mkTarget(3, "c", 30, 1, true, true),
	}
	m := vm("rules", "priority")
	m.RoutingRules = []domain.RoutingRule{
		{ID: "r1", Name: "disabled", Condition: "true", Targets: []int64{2}, Enabled: false},
		{ID: "r2", Name: "long-context", Condition: "tokens > 100000", Targets: []int64{2}, Enabled: true},
		{ID: "r3", Name: "fast", Condition: "header(\"x-route\") == \"fast\"", Targets: []int64{3, 100}, Enabled: true},
	}
	e := NewEngine(nil)
	// no rule matches -> strategy order
	res, err := e.Order(context.Background(), m, targets, Context{Tokens: 1000}, "openai", false)
	if err != nil || res.MatchedRuleID != "" || !eqIDs(ids(res.Candidates), []int64{1, 2, 3}) {
		t.Fatalf("no match: %v %v %v", res.MatchedRuleID, ids(res.Candidates), err)
	}
	// long context matches r2: target 2 first then remaining by priority.
	res, _ = e.Order(context.Background(), m, targets, Context{Tokens: 200000}, "openai", false)
	if res.MatchedRuleID != "r2" || res.MatchedRuleName != "long-context" || !eqIDs(ids(res.Candidates), []int64{2, 1, 3}) {
		t.Fatalf("long context: %+v %v", res.MatchedRuleID, ids(res.Candidates))
	}
	// header rule matches r3: target 3 first, unknown target 100 ignored, remaining fallback.
	res, _ = e.Order(context.Background(), m, targets, Context{Tokens: 1000, Headers: map[string]string{"x-route": "fast"}}, "openai", false)
	if res.MatchedRuleID != "r3" || !eqIDs(ids(res.Candidates), []int64{3, 1, 2}) {
		t.Fatalf("header rule: %+v %v", res.MatchedRuleID, ids(res.Candidates))
	}
	// Rule fallback disabled: only rule targets.
	m.RuleFallback = false
	res, _ = e.Order(context.Background(), m, targets, Context{Tokens: 200000}, "openai", false)
	if !eqIDs(ids(res.Candidates), []int64{2}) {
		t.Fatalf("no fallback: %v", ids(res.Candidates))
	}
	// Rule target not usable for protocol -> empty candidates in no-fallback mode.
	m.RoutingRules[1].Targets = []int64{2}
	targets[1].AnthropicEnabled = false
	_, err = e.Order(context.Background(), m, targets, Context{Tokens: 200000}, "anthropic", false)
	if !errors.Is(err, ErrNoCandidates) {
		t.Fatalf("expected ErrNoCandidates when rule target unsupported, got %v", err)
	}
}

func TestValidateRules(t *testing.T) {
	valid := map[int64]bool{1: true, 2: true}
	rules := []domain.RoutingRule{
		{Name: "A", Condition: "tokens > 10", Targets: []int64{2, 2, 1}, Enabled: true},
		{Name: "", Condition: "stream", Targets: []int64{1}, Enabled: true},
	}
	if err := ValidateRules(rules, valid); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rules[0].ID == "" || rules[1].ID == "" || rules[1].Name == "" {
		t.Fatalf("expected generated id/name: %+v", rules)
	}
	if len(rules[0].Targets) != 2 || rules[0].Targets[0] != 2 {
		t.Fatalf("duplicate targets not cleaned: %v", rules[0].Targets)
	}
	// duplicate rule IDs get uniquified
	rules = []domain.RoutingRule{{ID: "x", Name: "a", Condition: "true", Targets: []int64{1}, Enabled: true}, {ID: "x", Name: "b", Condition: "true", Targets: []int64{1}, Enabled: true}}
	if err := ValidateRules(rules, valid); err != nil || rules[0].ID == rules[1].ID {
		t.Fatalf("dup ids: %v %q %q", err, rules[0].ID, rules[1].ID)
	}
	bad := []domain.RoutingRule{
		{Name: "bad expr", Condition: "tokens >", Targets: []int64{1}, Enabled: true},
		{Name: "foreign target", Condition: "true", Targets: []int64{99}, Enabled: true},
		{Name: "no targets", Condition: "true", Targets: nil, Enabled: true},
	}
	for i := range bad {
		r := []domain.RoutingRule{bad[i]}
		if err := ValidateRules(r, valid); !domain.IsValidation(err) {
			t.Errorf("case %d: expected validation error, got %v", i, err)
		}
	}
	// disabled rule may have no targets
	if err := ValidateRules([]domain.RoutingRule{{Name: "off", Condition: "true", Enabled: false}}, valid); err != nil {
		t.Fatalf("disabled rule without targets: %v", err)
	}
}
