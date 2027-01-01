package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"eerouter/internal/config"
	"eerouter/internal/database"
	"eerouter/internal/domain"
	"eerouter/internal/store"
)

func openLiteStore(t *testing.T) *store.Store {
	t.Helper()
	ctx := context.Background()
	db, err := database.OpenSQLite(ctx, config.SQLiteConfig{Path: filepath.Join(t.TempDir(), "lite.db")})
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return store.NewSQLite(db)
}

func TestSQLiteCRUDAndStats(t *testing.T) {
	ctx := context.Background()
	st := openLiteStore(t)

	va := &domain.VirtualAccount{Name: "v1", APIKey: "ee-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Description: "50%_off", Enabled: true}
	if err := st.CreateVirtualAccount(ctx, va); err != nil {
		t.Fatalf("CreateVirtualAccount: %v", err)
	}
	if va.ID == 0 || va.CreatedAt.IsZero() {
		t.Fatalf("virtual account not populated: %+v", va)
	}
	// Duplicate name must map to ErrConflict.
	dup := &domain.VirtualAccount{Name: "v1", APIKey: "ee-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Enabled: true}
	if err := st.CreateVirtualAccount(ctx, dup); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate error = %v, want ErrConflict", err)
	}
	// LIKE search must treat % and _ literally.
	got, total, err := st.ListVirtualAccounts(ctx, "50%_", 1, 10)
	if err != nil || total != 1 || len(got) != 1 || !got[0].Enabled {
		t.Fatalf("ListVirtualAccounts = %+v, total=%d, err=%v", got, total, err)
	}
	if _, total, _ := st.ListVirtualAccounts(ctx, "%", 1, 10); total != 1 {
		t.Fatalf("literal %% search matched %d rows, want 1", total)
	}

	ra := &domain.RealAccount{Name: "r1", APIKey: "sk-test", OpenAIBaseURL: "http://x", OpenAIEnabled: true, AnthropicEnabled: false, Enabled: true}
	if err := st.CreateRealAccount(ctx, ra); err != nil {
		t.Fatalf("CreateRealAccount: %v", err)
	}
	rm := &domain.RealModel{RealAccountID: ra.ID, ModelID: "real-ok", ContextWindow: 1000, MaxOutputTokens: 100, Enabled: true}
	if err := st.CreateRealModel(ctx, rm); err != nil {
		t.Fatalf("CreateRealModel: %v", err)
	}
	vm := &domain.VirtualModel{VirtualAccountID: va.ID, ModelID: "virt", ContextWindow: 1000, MaxOutputTokens: 100, RoutingMode: domain.RoutingModePreset, RoutingStrategy: domain.StrategyPriority, Enabled: true, RuleFallback: true}
	if err := st.CreateVirtualModel(ctx, vm); err != nil {
		t.Fatalf("CreateVirtualModel: %v", err)
	}
	if err := st.AddTargets(ctx, vm.ID, []store.TargetInput{{RealModelID: rm.ID, Priority: 10, Weight: 1, Enabled: true}}); err != nil {
		t.Fatalf("AddTargets: %v", err)
	}
	targets, err := st.ListTargets(ctx, vm.ID)
	if err != nil || len(targets) != 1 {
		t.Fatalf("ListTargets = %+v, err=%v", targets, err)
	}
	if !targets[0].Usable() || !targets[0].OpenAIEnabled || targets[0].AnthropicEnabled {
		t.Fatalf("target bool flags wrong: %+v", targets[0])
	}

	// Usage and time/trend handling.
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		u := &domain.UsageRecord{
			RequestID: "req", VirtualAccountID: va.ID, VirtualAccountName: va.Name,
			VirtualModelID: vm.ID, VirtualModelName: vm.ModelID, RealAccountID: ra.ID, RealAccountName: ra.Name,
			RealModelID: rm.ID, RealModelName: rm.ModelID, Protocol: domain.ProtocolOpenAI,
			Success: i == 0, StatusCode: 200, PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15,
			LatencyMs: 100, CreatedAt: start.Add(time.Duration(i) * time.Minute),
		}
		if err := st.InsertUsage(ctx, u); err != nil {
			t.Fatalf("InsertUsage: %v", err)
		}
	}
	sum, err := st.Summarize(ctx, start, start.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if sum.Requests != 2 || sum.Successes != 1 || sum.TotalTokens != 30 {
		t.Fatalf("Summarize = %+v", sum)
	}
	trend, err := st.Trend(ctx, start, start.Add(24*time.Hour), 8)
	if err != nil || len(trend) != 1 || trend[0].Date != "2026-01-01" {
		t.Fatalf("Trend = %+v, err=%v", trend, err)
	}
	recent, err := st.RecentUsage(ctx, 10)
	if err != nil || len(recent) != 2 || !recent[1].Success {
		t.Fatalf("RecentUsage = %+v, err=%v", recent, err)
	}

	// Settings upsert.
	if err := st.SetSetting(ctx, "k", "v1"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if err := st.SetSetting(ctx, "k", "v2"); err != nil {
		t.Fatalf("SetSetting update: %v", err)
	}
	if v, err := st.GetSetting(ctx, "k"); err != nil || v != "v2" {
		t.Fatalf("GetSetting = %q, %v", v, err)
	}

	// Deleting the real account must cascade to models, targets and prune rules.
	if err := st.DeleteRealAccount(ctx, ra.ID); err != nil {
		t.Fatalf("DeleteRealAccount: %v", err)
	}
	if targets, err := st.ListTargets(ctx, vm.ID); err != nil || len(targets) != 0 {
		t.Fatalf("targets after cascade = %+v, err=%v", targets, err)
	}
	if _, err := st.GetRealModel(ctx, rm.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("real model after cascade err = %v, want ErrNotFound", err)
	}
}

func TestUsageCleanup(t *testing.T) {
	ctx := context.Background()
	st := openLiteStore(t)

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	type rec struct {
		vmID   int64
		vmName string
		raID   int64
		raName string
		at     time.Time
	}
	recs := []rec{
		{1, "vm-a", 10, "ra-x", base},
		{1, "vm-a", 10, "ra-x", base.Add(24 * time.Hour)},
		{2, "vm-b", 10, "ra-x", base},
		{2, "vm-b", 20, "ra-y", base.Add(48 * time.Hour)},
	}
	for i, r := range recs {
		u := &domain.UsageRecord{
			RequestID: "req", VirtualAccountID: 1, VirtualAccountName: "va",
			VirtualModelID: r.vmID, VirtualModelName: r.vmName,
			RealAccountID: r.raID, RealAccountName: r.raName,
			RealModelID: r.raID*100 + r.vmID, RealModelName: r.vmName + "-real",
			Protocol: domain.ProtocolOpenAI, Success: true, StatusCode: 200,
			TotalTokens: i + 1, CreatedAt: r.at,
		}
		if err := st.InsertUsage(ctx, u); err != nil {
			t.Fatalf("InsertUsage: %v", err)
		}
	}

	ents, err := st.UsageEntities(ctx, "virtual_model")
	if err != nil || len(ents) != 2 || ents[0].EntityName != "vm-a" || ents[1].EntityName != "vm-b" {
		t.Fatalf("UsageEntities = %+v, err=%v", ents, err)
	}
	if ents[0].ParentName != "va" {
		t.Fatalf("UsageEntities parent = %q, want va", ents[0].ParentName)
	}

	cutoff := base.Add(24 * time.Hour) // strictly before day 2
	// All records before day 2.
	if n, err := st.CountUsageBefore(ctx, store.UsageCleanupFilter{Before: cutoff}); err != nil || n != 2 {
		t.Fatalf("CountUsageBefore all = %d, %v", n, err)
	}
	// Only virtual model 1 before day 2.
	f := store.UsageCleanupFilter{Before: cutoff, Dimension: "virtual_model", EntityID: 1}
	if n, err := st.CountUsageBefore(ctx, f); err != nil || n != 1 {
		t.Fatalf("CountUsageBefore vm1 = %d, %v", n, err)
	}
	if n, err := st.DeleteUsageBefore(ctx, f); err != nil || n != 1 {
		t.Fatalf("DeleteUsageBefore vm1 = %d, %v", n, err)
	}
	if n, err := st.CountUsageBefore(ctx, store.UsageCleanupFilter{Before: cutoff}); err != nil || n != 1 {
		t.Fatalf("after delete CountUsageBefore all = %d, %v", n, err)
	}
	// Delete remaining records before day 3.
	if n, err := st.DeleteUsageBefore(ctx, store.UsageCleanupFilter{Before: base.Add(72 * time.Hour)}); err != nil || n != 3 {
		t.Fatalf("DeleteUsageBefore all = %d, %v", n, err)
	}
	recent, err := st.RecentUsage(ctx, 10)
	if err != nil || len(recent) != 0 {
		t.Fatalf("RecentUsage after cleanup = %+v, %v", recent, err)
	}
}
