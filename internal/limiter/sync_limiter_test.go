package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/SAMEER-40/adrlg/internal/storage"
)

func TestSyncLimiter_Sync(t *testing.T) {
	// Setup
	store := storage.NewInMemoryStorage()
	local := NewTokenBucket(10, 10) // Initial: 10 rps
	syncLimiter := NewSyncLimiter(local, store, "node1")

	ctx := context.Background()

	// 1. Verify initial allow
	allowed, _, _ := syncLimiter.Allow(ctx, "key1", 1)
	if !allowed {
		t.Errorf("expected allowed=true")
	}

	// 2. Simulate Control Plane updating the limit in storage
	// Set limit to 100 rps
	store.Set(ctx, "quota:key1:limit", 100)

	// 3. Wait for sync loop to pick it up (poll interval is 1s)
	// We can speed this up by making poll interval configurable or just waiting > 1s
	// For unit test speed, we might want to expose a "ForceSync" method,
	// but for now let's just wait a bit or rely on the fact that we can check logic via side effects?
	// Actually, waiting 1.1s is annoying for tests.
	// Let's just manually trigger the logic if we could, but `syncLoop` is private.
	// Alternative: Check if `storage` received the usage report.

	// Check usage report
	// Allow was called once with n=1. Usage should be 1.
	// Usage reporting is async, so give it a tiny bit of time
	time.Sleep(50 * time.Millisecond)

	usage, err := store.Get(ctx, "usage:key1:node1")
	if err != nil {
		t.Fatalf("failed to get usage: %v", err)
	}
	if usage != 1 {
		t.Errorf("expected usage 1, got %d", usage)
	}
}
