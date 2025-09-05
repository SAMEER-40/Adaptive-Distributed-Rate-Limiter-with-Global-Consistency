package storage

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryStorage_Increment(t *testing.T) {
	s := NewInMemoryStorage()
	ctx := context.Background()

	val, err := s.Increment(ctx, "key1", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 10 {
		t.Errorf("expected 10, got %d", val)
	}

	val, err = s.Increment(ctx, "key1", 5)
	if val != 15 {
		t.Errorf("expected 15, got %d", val)
	}
}

func TestInMemoryStorage_Lease(t *testing.T) {
	s := NewInMemoryStorage()
	ctx := context.Background()

	// 1. Acquire lease
	err := s.PutLease(ctx, "resource1", 100*time.Millisecond, "node1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 2. Try acquire by another node (should fail)
	err = s.PutLease(ctx, "resource1", 100*time.Millisecond, "node2")
	if err == nil {
		t.Errorf("expected error, got nil")
	}

	// 3. Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// 4. Acquire by another node (should succeed)
	err = s.PutLease(ctx, "resource1", 100*time.Millisecond, "node2")
	if err != nil {
		t.Errorf("unexpected error after expiry: %v", err)
	}
}

func TestInMemoryStorage_Snapshot(t *testing.T) {
	s := NewInMemoryStorage()
	ctx := context.Background()

	s.Increment(ctx, "key1", 42)

	r, err := s.Snapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot failed: %v", err)
	}

	if r == nil {
		t.Errorf("expected reader, got nil")
	}
}
