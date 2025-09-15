package limiter

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SAMEER-40/adrlg/internal"
	"github.com/SAMEER-40/adrlg/internal/observability"
)

// SyncLimiter wraps a local Limiter and syncs limits/usage with shared storage.
type SyncLimiter struct {
	local   *TokenBucket
	storage internal.Storage
	nodeID  string
}

// NewSyncLimiter creates a new SyncLimiter.
func NewSyncLimiter(local *TokenBucket, storage internal.Storage, nodeID string) *SyncLimiter {
	sl := &SyncLimiter{
		local:   local,
		storage: storage,
		nodeID:  nodeID,
	}
	// Start sync loop in background
	go sl.syncLoop(context.Background())
	return sl
}

// Allow delegates to the local limiter.
func (sl *SyncLimiter) Allow(ctx context.Context, key string, n int) (bool, int64, error) {
	// 1. Check Local Token Bucket (Fast Path)
	allowed, remaining, err := sl.local.Allow(ctx, key, n)
	if err != nil {
		observability.RequestCount.WithLabelValues(key, "error", sl.nodeID).Inc()
		return false, 0, err
	}

	if !allowed {
		// Local limit exceeded
		observability.RequestCount.WithLabelValues(key, "denied_local", sl.nodeID).Inc()
		return false, remaining, nil
	}

	// 2. Check Global Quota (Sync Path)
	// For MVP, we just check if we have enough "global tokens" allocated to this node.
	// We read "quota:<key>:limit" from storage.
	limitKey := fmt.Sprintf("quota:%s:limit", key)
	limit, err := sl.storage.Get(ctx, limitKey)
	if err != nil {
		// If error or key not found, fail open or closed?
		// Let's fail open for now but log error, or assume default limit.
		// For safety, let's assume allowed if local bucket allowed.
		observability.RequestCount.WithLabelValues(key, "allowed_fallback", sl.nodeID).Inc()
		return true, remaining, nil
	}

	// Check usage
	usageKey := fmt.Sprintf("usage:%s:%s", key, sl.nodeID)
	currentUsage, err := sl.storage.Increment(ctx, usageKey, int64(n))
	if err != nil {
		observability.RequestCount.WithLabelValues(key, "error_storage", sl.nodeID).Inc()
		return false, 0, err
	}

	if currentUsage > limit {
		// Global limit exceeded for this node
		observability.RequestCount.WithLabelValues(key, "denied_global", sl.nodeID).Inc()
		return false, 0, nil
	}

	observability.RequestCount.WithLabelValues(key, "allowed", sl.nodeID).Inc()
	return true, remaining, nil
}

// Reserve delegates to local limiter.
func (sl *SyncLimiter) Reserve(ctx context.Context, key string, n int, ttl time.Duration) (string, bool, error) {
	return sl.local.Reserve(ctx, key, n, ttl)
}

// syncLoop periodically fetches updated limits from storage.
func (sl *SyncLimiter) syncLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Poll for limit updates
			// We assume we know the keys we care about. For MVP, let's just check "key1".
			// In reality, we'd iterate over active keys in the TokenBucket.
			key := "key1" // Hardcoded for demo
			storageKey := fmt.Sprintf("quota:%s:limit", key)

			limit, err := sl.storage.Get(ctx, storageKey)
			if err == nil && limit > 0 {
				// Update local bucket capacity/rate
				// Note: TokenBucket struct needs to expose a way to update rate/capacity safely.
				// For now, we'll access fields directly if in same package, or add a method.
				// Since we are in `limiter` package, we can access private fields if we want,
				// but better to add a UpdateConfig method to TokenBucket.
				sl.local.UpdateConfig(float64(limit), limit)
				log.Printf("[DataPlane] Updated limit for %s to %d", key, limit)
			}
		}
	}
}
