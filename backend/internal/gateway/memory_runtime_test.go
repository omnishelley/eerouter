package gateway

import (
	"context"
	"testing"
	"time"
)

func TestMemoryRuntime(t *testing.T) {
	ctx := context.Background()
	rt := NewMemoryRuntime(0.5, 50*time.Millisecond)

	if got := rt.RoundRobinStart(ctx, "rr:1", 3); got != 0 {
		t.Fatalf("first RoundRobinStart = %d, want 0", got)
	}
	if got := rt.RoundRobinStart(ctx, "rr:1", 3); got != 1 {
		t.Fatalf("second RoundRobinStart = %d, want 1", got)
	}
	if got := rt.RoundRobinPeek(ctx, "rr:1", 3); got != 2 {
		t.Fatalf("RoundRobinPeek = %d, want 2", got)
	}

	rt.ObserveLatency(ctx, 7, 100)
	rt.ObserveLatency(ctx, 7, 200)
	if v, ok := rt.Latency(ctx, 7); !ok || v != 150 {
		t.Fatalf("Latency = %v, %v; want 150, true", v, ok)
	}

	rt.SetCooldown(ctx, 9)
	if !rt.InCooldown(ctx, []int64{9, 10})[9] || rt.InCooldown(ctx, []int64{10})[10] {
		t.Fatalf("InCooldown mismatch")
	}
	rt.ClearCooldown(ctx, 9)
	if rt.InCooldown(ctx, []int64{9})[9] {
		t.Fatalf("ClearCooldown did not clear")
	}
	rt.SetCooldown(ctx, 9)
	time.Sleep(70 * time.Millisecond)
	if rt.InCooldown(ctx, []int64{9})[9] {
		t.Fatalf("cooldown did not expire")
	}
}
