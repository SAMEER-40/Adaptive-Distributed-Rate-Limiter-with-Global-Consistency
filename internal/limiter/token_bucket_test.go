package limiter

import (
	"context"
	"testing"
	"time"
)

func TestTokenBucket_Allow(t *testing.T) {
	// Rate: 10 tokens/sec, Capacity: 10
	tb := NewTokenBucket(10, 10)
	ctx := context.Background()

	// 1. Initial burst
	allowed, remaining, err := tb.Allow(ctx, "key1", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Errorf("expected allowed=true, got false")
	}
	if remaining != 5 {
		t.Errorf("expected remaining=5, got %d", remaining)
	}

	// 2. Consume rest
	allowed, remaining, err = tb.Allow(ctx, "key1", 5)
	if !allowed {
		t.Errorf("expected allowed=true, got false")
	}
	if remaining != 0 {
		t.Errorf("expected remaining=0, got %d", remaining)
	}

	// 3. Exceed capacity
	allowed, _, err = tb.Allow(ctx, "key1", 1)
	if allowed {
		t.Errorf("expected allowed=false, got true")
	}

	// 4. Refill
	// Wait 0.1s -> should add 1 token (10 tokens/sec * 0.1s = 1)
	time.Sleep(110 * time.Millisecond)

	allowed, remaining, err = tb.Allow(ctx, "key1", 1)
	if !allowed {
		t.Errorf("expected allowed=true after refill, got false")
	}
}

func TestTokenBucket_Burst(t *testing.T) {
	// Rate: 1 token/sec, Capacity: 5
	tb := NewTokenBucket(1, 5)
	ctx := context.Background()

	// Should allow burst of 5
	allowed, _, _ := tb.Allow(ctx, "key1", 5)
	if !allowed {
		t.Errorf("expected burst allowed")
	}

	// Should reject next
	allowed, _, _ = tb.Allow(ctx, "key1", 1)
	if allowed {
		t.Errorf("expected reject after burst")
	}
}
