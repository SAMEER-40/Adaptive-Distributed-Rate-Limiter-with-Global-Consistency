package limiter

import (
	"context"
	"errors"
	"sync"
	"time"
)

// TokenBucket implements the internal.Limiter interface using the token bucket algorithm.
type TokenBucket struct {
	rate       float64    // Tokens added per second
	capacity   int64      // Maximum burst size
	tokens     float64    // Current tokens
	lastUpdate time.Time  // Last time tokens were updated
	mu         sync.Mutex // Mutex for thread safety
}

// NewTokenBucket creates a new TokenBucket limiter.
func NewTokenBucket(rate float64, capacity int64) *TokenBucket {
	return &TokenBucket{
		rate:       rate,
		capacity:   capacity,
		tokens:     float64(capacity), // Start full
		lastUpdate: time.Now(),
	}
}

// Allow checks if the request is allowed.
func (tb *TokenBucket) Allow(ctx context.Context, key string, n int) (bool, int64, error) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens >= float64(n) {
		tb.tokens -= float64(n)
		return true, int64(tb.tokens), nil
	}

	return false, int64(tb.tokens), nil
}

// Reserve reserves tokens for a duration.
func (tb *TokenBucket) Reserve(ctx context.Context, key string, n int, ttl time.Duration) (string, bool, error) {
	// TODO: Implement reservation logic
	return "", false, errors.New("not implemented")
}

// refill calculates new tokens based on time elapsed.
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastUpdate).Seconds()

	// Add tokens based on rate
	newTokens := elapsed * tb.rate
	tb.tokens += newTokens

	// Cap at capacity
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}

	tb.lastUpdate = now
}

// UpdateConfig updates the rate and capacity of the bucket thread-safely.
func (tb *TokenBucket) UpdateConfig(newRate float64, newCapacity int64) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.rate = newRate
	tb.capacity = newCapacity
	// Optionally clamp tokens to new capacity
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}
}
