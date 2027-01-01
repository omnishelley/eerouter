package routing

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"

	"eerouter/internal/domain"
	"eerouter/internal/i18n"
)

// ErrNoCandidates means no enabled mapping can serve the requested protocol.
var ErrNoCandidates = errors.New("no available upstream candidates")

// Runtime supplies the small amount of shared state routing strategies need:
// round-robin cursors and observed latencies. Implementations may be backed by
// Redis; a nil Runtime disables both (useful in tests and previews).
type Runtime interface {
	// RoundRobinStart atomically advances the cursor and returns an index in [0,n).
	RoundRobinStart(ctx context.Context, key string, n int) int
	// RoundRobinPeek returns the index the next RoundRobinStart would use without advancing.
	RoundRobinPeek(ctx context.Context, key string, n int) int
	// Latency returns the smoothed latency in milliseconds for a target, if known.
	Latency(ctx context.Context, targetID int64) (float64, bool)
}

type Engine struct {
	rt       Runtime
	randIntn func(n int) int
}

func NewEngine(rt Runtime) *Engine {
	return &Engine{rt: rt, randIntn: rand.Intn}
}

// OrderResult is the ordered candidate list plus the custom rule that matched.
type OrderResult struct {
	Candidates      []domain.Target `json:"candidates"`
	MatchedRuleID   string          `json:"matched_rule_id,omitempty"`
	MatchedRuleName string          `json:"matched_rule_name,omitempty"`
}

// Order applies the virtual model's routing configuration.
//
//   - eligible targets are those enabled at every level and able to speak protocol
//     (when protocol is empty, protocol capability is not checked);
//   - in "rules" mode the first matching enabled rule puts its ordered targets first;
//     remaining eligible targets follow in strategy order when RuleFallback is set;
//   - within the selected set the preset strategy (priority, weighted, round_robin,
//     least_latency) decides the order.
//
// preview=true keeps round-robin cursors untouched.
func (e *Engine) Order(ctx context.Context, vm *domain.VirtualModel, targets []domain.Target, rc Context, protocol string, preview bool) (OrderResult, error) {
	eligible := make([]domain.Target, 0, len(targets))
	for _, t := range targets {
		if !t.Usable() {
			continue
		}
		if protocol != "" && !t.Supports(protocol) {
			continue
		}
		eligible = append(eligible, t)
	}
	if len(eligible) == 0 {
		return OrderResult{Candidates: []domain.Target{}}, ErrNoCandidates
	}

	base, err := e.baseOrder(ctx, vm, eligible, preview)
	if err != nil {
		return OrderResult{}, err
	}

	if vm.RoutingMode == domain.RoutingModeRules {
		for _, rule := range vm.RoutingRules {
			if !rule.Enabled {
				continue
			}
			expr, err := Parse(rule.Condition)
			if err != nil {
				continue
			}
			ok, err := expr.Eval(rc)
			if err != nil || !ok {
				continue
			}
			byID := make(map[int64]domain.Target, len(eligible))
			for _, t := range eligible {
				byID[t.ID] = t
			}
			chosen := make([]domain.Target, 0, len(eligible))
			seen := make(map[int64]bool, len(eligible))
			for _, id := range rule.Targets {
				if t, exists := byID[id]; exists && !seen[id] {
					chosen = append(chosen, t)
					seen[id] = true
				}
			}
			if vm.RuleFallback {
				for _, t := range base {
					if !seen[t.ID] {
						chosen = append(chosen, t)
						seen[t.ID] = true
					}
				}
			}
			if len(chosen) == 0 {
				// The first matching rule pins the request to targets that cannot
				// serve this protocol (or are disabled) and fallback is off.
				return OrderResult{Candidates: []domain.Target{}, MatchedRuleID: rule.ID, MatchedRuleName: rule.Name}, ErrNoCandidates
			}
			return OrderResult{Candidates: chosen, MatchedRuleID: rule.ID, MatchedRuleName: rule.Name}, nil
		}
	}
	return OrderResult{Candidates: base}, nil
}

func (e *Engine) baseOrder(ctx context.Context, vm *domain.VirtualModel, eligible []domain.Target, preview bool) ([]domain.Target, error) {
	out := make([]domain.Target, len(eligible))
	copy(out, eligible)
	strategy := vm.RoutingStrategy
	if !domain.ValidStrategy(strategy) {
		strategy = domain.StrategyPriority
	}
	switch strategy {
	case domain.StrategyPriority:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Priority != out[j].Priority {
				return out[i].Priority < out[j].Priority
			}
			return out[i].ID < out[j].ID
		})
	case domain.StrategyWeighted:
		e.weightedOrder(out)
	case domain.StrategyRoundRobin:
		sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
		if e.rt != nil {
			start := 0
			key := fmt.Sprintf("rr:%d", vm.ID)
			if preview {
				start = e.rt.RoundRobinPeek(ctx, key, len(out))
			} else {
				start = e.rt.RoundRobinStart(ctx, key, len(out))
			}
			start = ((start % len(out)) + len(out)) % len(out)
			if start != 0 {
				rotated := make([]domain.Target, 0, len(out))
				rotated = append(rotated, out[start:]...)
				rotated = append(rotated, out[:start]...)
				out = rotated
			}
		}
	case domain.StrategyLeastLatency:
		type lat struct {
			ms  float64
			ok  bool
			idx int
		}
		lats := make(map[int64]lat, len(out))
		for i, t := range out {
			var l lat
			l.idx = i
			if e.rt != nil {
				l.ms, l.ok = e.rt.Latency(ctx, t.ID)
			}
			lats[t.ID] = l
		}
		sort.SliceStable(out, func(i, j int) bool {
			a, b := lats[out[i].ID], lats[out[j].ID]
			// Unknown latencies are probed first so they get measured.
			if a.ok != b.ok {
				return !a.ok
			}
			if a.ok && a.ms != b.ms {
				return a.ms < b.ms
			}
			if out[i].Priority != out[j].Priority {
				return out[i].Priority < out[j].Priority
			}
			return out[i].ID < out[j].ID
		})
	}
	return out, nil
}

func (e *Engine) weightedOrder(out []domain.Target) {
	pool := make([]domain.Target, len(out))
	copy(pool, out)
	rnd := e.randIntn
	if rnd == nil {
		rnd = rand.Intn
	}
	for i := 0; i < len(out); i++ {
		if len(pool) == 1 {
			out[i] = pool[0]
			break
		}
		total := 0
		for _, t := range pool {
			w := t.Weight
			if w <= 0 {
				w = 1
			}
			total += w
		}
		pick := rnd(total)
		acc := 0
		chosen := 0
		for j, t := range pool {
			w := t.Weight
			if w <= 0 {
				w = 1
			}
			acc += w
			if pick < acc {
				chosen = j
				break
			}
		}
		out[i] = pool[chosen]
		pool = append(pool[:chosen], pool[chosen+1:]...)
	}
}

// ValidateRules checks rule structure, expressions and target ownership.
// validTargets may be nil on create, in which case rules must be empty.
func ValidateRules(rules []domain.RoutingRule, validTargets map[int64]bool) error {
	if len(rules) > 50 {
		return domain.Invalid("routing.tooManyRules")
	}
	seenIDs := make(map[string]bool, len(rules))
	for i := range rules {
		r := &rules[i]
		idx := i18n.E("routing.ruleLabel", i+1)
		if len([]rune(r.Name)) > 80 {
			return domain.Invalid("routing.ruleNameTooLong", idx)
		}
		if r.Name == "" {
			r.Name = fmt.Sprintf("Rule %d", i+1)
		}
		if _, err := Parse(r.Condition); err != nil {
			return domain.Invalid("routing.ruleInvalidCondition", idx, r.Name, err)
		}
		seenTarget := make(map[int64]bool, len(r.Targets))
		cleaned := make([]int64, 0, len(r.Targets))
		for _, id := range r.Targets {
			if validTargets != nil && !validTargets[id] {
				return domain.Invalid("routing.ruleTargetInvalid", idx, r.Name, id)
			}
			if !seenTarget[id] {
				seenTarget[id] = true
				cleaned = append(cleaned, id)
			}
		}
		r.Targets = cleaned
		if len(r.Targets) == 0 && r.Enabled {
			return domain.Invalid("routing.ruleNoTarget", idx, r.Name)
		}
		if r.ID == "" {
			r.ID = fmt.Sprintf("rule-%d", i+1)
		}
		base := r.ID
		for n := 2; seenIDs[r.ID]; n++ {
			r.ID = fmt.Sprintf("%s-%d", base, n)
		}
		seenIDs[r.ID] = true
	}
	return nil
}
