package gateway

import (
	"context"
	"sync"
	"time"
)

// MemoryRuntime is the single-instance, in-process implementation of
// RuntimeStore used by lite mode (no Redis). Routing state is lost on restart
// and not shared between instances.
type MemoryRuntime struct {
	mu        sync.Mutex
	alpha     float64
	cooldown  time.Duration
	rr        map[string]int64
	latency   map[int64]float64
	coolUntil map[int64]time.Time
}

func NewMemoryRuntime(alpha float64, cooldown time.Duration) *MemoryRuntime {
	if alpha <= 0 || alpha > 1 {
		alpha = 0.3
	}
	return &MemoryRuntime{
		alpha:     alpha,
		cooldown:  cooldown,
		rr:        make(map[string]int64),
		latency:   make(map[int64]float64),
		coolUntil: make(map[int64]time.Time),
	}
}

func (m *MemoryRuntime) RoundRobinStart(_ context.Context, key string, n int) int {
	if m == nil || n <= 0 {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.rr[key] + 1
	m.rr[key] = v
	return int((v - 1) % int64(n))
}

func (m *MemoryRuntime) RoundRobinPeek(_ context.Context, key string, n int) int {
	if m == nil || n <= 0 {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := m.rr[key] % int64(n)
	if idx < 0 {
		idx += int64(n)
	}
	return int(idx)
}

func (m *MemoryRuntime) Latency(_ context.Context, targetID int64) (float64, bool) {
	if m == nil {
		return 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.latency[targetID]
	return v, ok
}

func (m *MemoryRuntime) ObserveLatency(_ context.Context, targetID int64, latencyMs float64) {
	if m == nil {
		return
	}
	if latencyMs < 1 {
		latencyMs = 1
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.latency[targetID]; ok {
		m.latency[targetID] = (1-m.alpha)*old + m.alpha*latencyMs
	} else {
		m.latency[targetID] = latencyMs
	}
}

func (m *MemoryRuntime) SetCooldown(_ context.Context, targetID int64) {
	if m == nil || m.cooldown <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.coolUntil[targetID] = time.Now().Add(m.cooldown)
}

func (m *MemoryRuntime) ClearCooldown(_ context.Context, targetID int64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.coolUntil, targetID)
}

func (m *MemoryRuntime) InCooldown(_ context.Context, targetIDs []int64) map[int64]bool {
	out := make(map[int64]bool, len(targetIDs))
	if m == nil || len(targetIDs) == 0 {
		return out
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range targetIDs {
		until, ok := m.coolUntil[id]
		if !ok {
			continue
		}
		if now.Before(until) {
			out[id] = true
		} else {
			delete(m.coolUntil, id)
		}
	}
	return out
}

var _ RuntimeStore = (*MemoryRuntime)(nil)
var _ RuntimeStore = (*Runtime)(nil)
