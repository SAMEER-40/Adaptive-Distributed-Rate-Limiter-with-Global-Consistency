package control

import (
	"context"
	"testing"

	"github.com/SAMEER-40/adrlg/internal/membership"
	"github.com/SAMEER-40/adrlg/internal/storage"
)

func TestQuotaAllocator_Rebalance(t *testing.T) {
	// Setup dependencies
	mem := membership.NewSimpleRaft("node1", "localhost:8080")
	store := storage.NewInMemoryStorage()

	// Force leader so it runs rebalance logic
	mem.ForceLeader(true)

	// Global limit of 1000 for "api_v1"
	limits := map[string]int64{"api_v1": 1000}
	allocator := NewQuotaAllocator(mem, store, limits, nil)

	// Run rebalance manually (or wait for ticker, but manual is faster/deterministic)
	ctx := context.Background()
	if err := allocator.rebalance(ctx); err != nil {
		t.Fatalf("rebalance failed: %v", err)
	}

	// Verify storage has the correct limit
	// With 1 node (default assumption in code), limit should be 1000
	val, err := store.Get(ctx, "quota:api_v1:limit")
	if err != nil {
		t.Fatalf("failed to get quota from storage: %v", err)
	}
	if val != 1000 {
		t.Errorf("expected quota 1000, got %d", val)
	}
}

func TestQuotaAllocator_Adaptive(t *testing.T) {
	mem := membership.NewSimpleRaft("node1", "localhost:8080")
	store := storage.NewInMemoryStorage()
	mem.ForceLeader(true)

	// Initial limit: 100
	limits := map[string]int64{"api_v1": 100}
	allocator := NewQuotaAllocator(mem, store, limits, nil)
	ctx := context.Background()

	// 1. Simulate High Usage
	// We need rate > 80 (0.8 * 100).
	// Interval is 2s. So we need delta > 160.
	// Let's set usage to 200.
	store.Set(ctx, "usage:api_v1:dataplane-1", 200)

	// Run rebalance. Delta = 200 - 0 = 200. Rate = 100.
	// Utilization = 100 / 100 = 1.0 > 0.8.
	// Should increase by 1.2x -> 120.
	// Should increase by 1.2x -> 120.
	allocator.rebalance(ctx)

	val, _ := store.Get(ctx, "quota:api_v1:limit")
	if val != 120 {
		t.Errorf("expected increased quota 120, got %d", val)
	}

	// 2. Simulate Low Usage
	// Current limit 120. We need utilization < 0.2.
	// EWMA decays slowly. We need multiple ticks with low usage.
	// Previous smoothed was 100.
	// Tick 1: Rate 10 -> Smoothed 55. Util 0.46.
	// Tick 2: Rate 10 -> Smoothed 32.5. Util 0.27.
	// Tick 3: Rate 10 -> Smoothed 21.25. Util 0.17 (< 0.2).

	for i := 0; i < 3; i++ {
		// Increment usage slightly to keep rate low but positive
		store.Set(ctx, "usage:api_v1:dataplane-1", 220+int64(i*20))
		allocator.rebalance(ctx)
	}

	val, _ = store.Get(ctx, "quota:api_v1:limit")
	if val != 108 {
		t.Errorf("expected decreased quota 108, got %d", val)
	}
}
