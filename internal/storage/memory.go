package storage

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"io"
	"sync"
	"time"
)

// InMemoryStorage implements the internal.Storage interface using in-memory maps.
type InMemoryStorage struct {
	counters map[string]int64
	leases   map[string]leaseInfo
	mu       sync.RWMutex
}

type leaseInfo struct {
	Owner     string
	ExpiresAt time.Time
}

// NewInMemoryStorage creates a new InMemoryStorage.
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		counters: make(map[string]int64),
		leases:   make(map[string]leaseInfo),
	}
}

// Increment atomically increments a counter by delta.
func (s *InMemoryStorage) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counters[key] += delta
	return s.counters[key], nil
}

// Set sets a counter to a specific value.
func (s *InMemoryStorage) Set(ctx context.Context, key string, value int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counters[key] = value
	return nil
}

// Get returns the current value of a counter.
func (s *InMemoryStorage) Get(ctx context.Context, key string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.counters[key], nil
}

// PutLease acquires a lease for a key.
func (s *InMemoryStorage) PutLease(ctx context.Context, key string, ttl time.Duration, owner string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if existing, ok := s.leases[key]; ok {
		if existing.ExpiresAt.After(now) && existing.Owner != owner {
			return errors.New("lease already held by another owner")
		}
	}

	s.leases[key] = leaseInfo{
		Owner:     owner,
		ExpiresAt: now.Add(ttl),
	}
	return nil
}

// Snapshot returns a reader for the current state.
func (s *InMemoryStorage) Snapshot(ctx context.Context) (io.Reader, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Deep copy state to avoid race conditions during serialization
	state := struct {
		Counters map[string]int64
		Leases   map[string]leaseInfo
	}{
		Counters: make(map[string]int64, len(s.counters)),
		Leases:   make(map[string]leaseInfo, len(s.leases)),
	}

	for k, v := range s.counters {
		state.Counters[k] = v
	}
	for k, v := range s.leases {
		state.Leases[k] = v
	}

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(state); err != nil {
		return nil, err
	}

	return &buf, nil
}
