package gateway

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RuntimeStore is the routing runtime state used by the gateway and the
// routing engine. Runtime stores it in Redis (standard mode); MemoryRuntime
// keeps the same state in process memory for lite mode.
type RuntimeStore interface {
	RoundRobinStart(ctx context.Context, key string, n int) int
	RoundRobinPeek(ctx context.Context, key string, n int) int
	Latency(ctx context.Context, targetID int64) (float64, bool)
	ObserveLatency(ctx context.Context, targetID int64, latencyMs float64)
	SetCooldown(ctx context.Context, targetID int64)
	ClearCooldown(ctx context.Context, targetID int64)
	InCooldown(ctx context.Context, targetIDs []int64) map[int64]bool
}

// Runtime stores routing runtime state in Redis: round-robin cursors, latency
// EWMA values and failure cooldowns. Failures are logged nowhere here; callers
// treat missing values and errors as "no information" so routing still works
// when Redis is briefly unavailable.
type Runtime struct {
	rdb      *redis.Client
	prefix   string
	alpha    float64
	cooldown time.Duration
}

func NewRuntime(rdb *redis.Client, prefix string, alpha float64, cooldown time.Duration) *Runtime {
	return &Runtime{rdb: rdb, prefix: prefix, alpha: alpha, cooldown: cooldown}
}

func (rt *Runtime) key(parts string) string { return rt.prefix + parts }

func (rt *Runtime) RoundRobinStart(ctx context.Context, key string, n int) int {
	if n <= 0 || rt == nil || rt.rdb == nil {
		return 0
	}
	v, err := rt.rdb.Incr(ctx, rt.key(key)).Result()
	if err != nil {
		return 0
	}
	return int((v - 1) % int64(n))
}

func (rt *Runtime) RoundRobinPeek(ctx context.Context, key string, n int) int {
	if n <= 0 || rt == nil || rt.rdb == nil {
		return 0
	}
	v, err := rt.rdb.Get(ctx, rt.key(key)).Int64()
	if err != nil {
		return 0
	}
	idx := v % int64(n)
	if idx < 0 {
		idx += int64(n)
	}
	return int(idx)
}

func (rt *Runtime) latencyKey(targetID int64) string {
	return rt.key(fmt.Sprintf("latency:%d", targetID))
}

func (rt *Runtime) Latency(ctx context.Context, targetID int64) (float64, bool) {
	if rt == nil || rt.rdb == nil {
		return 0, false
	}
	s, err := rt.rdb.Get(ctx, rt.latencyKey(targetID)).Result()
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ObserveLatency folds a new latency sample (ms) into the target's EWMA.
func (rt *Runtime) ObserveLatency(ctx context.Context, targetID int64, latencyMs float64) {
	if rt == nil || rt.rdb == nil {
		return
	}
	if latencyMs < 1 {
		latencyMs = 1
	}
	next := latencyMs
	if old, ok := rt.Latency(ctx, targetID); ok {
		next = (1-rt.alpha)*old + rt.alpha*latencyMs
	}
	_ = rt.rdb.Set(ctx, rt.latencyKey(targetID), strconv.FormatFloat(next, 'f', 2, 64), time.Hour).Err()
}

func (rt *Runtime) cooldownKey(targetID int64) string {
	return rt.key(fmt.Sprintf("cooldown:%d", targetID))
}

func (rt *Runtime) SetCooldown(ctx context.Context, targetID int64) {
	if rt == nil || rt.rdb == nil {
		return
	}
	_ = rt.rdb.Set(ctx, rt.cooldownKey(targetID), "1", rt.cooldown).Err()
}

func (rt *Runtime) ClearCooldown(ctx context.Context, targetID int64) {
	if rt == nil || rt.rdb == nil {
		return
	}
	_ = rt.rdb.Del(ctx, rt.cooldownKey(targetID)).Err()
}

// InCooldown checks several targets at once. Errors yield an empty set (fail open).
func (rt *Runtime) InCooldown(ctx context.Context, targetIDs []int64) map[int64]bool {
	out := make(map[int64]bool, len(targetIDs))
	if rt == nil || rt.rdb == nil || len(targetIDs) == 0 {
		return out
	}
	pipe := rt.rdb.Pipeline()
	cmds := make([]*redis.IntCmd, len(targetIDs))
	for i, id := range targetIDs {
		cmds[i] = pipe.Exists(ctx, rt.cooldownKey(id))
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return out
	}
	for i, id := range targetIDs {
		if cmds[i].Val() > 0 {
			out[id] = true
		}
	}
	return out
}
