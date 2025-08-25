package internal

import (
	"context"
	"io"
	"time"
)

// Storage defines the interface for pluggable storage backends.
type Storage interface {
	Increment(ctx context.Context, key string, delta int64) (newVal int64, err error)
	Set(ctx context.Context, key string, value int64) error
	Get(ctx context.Context, key string) (int64, error)
	PutLease(ctx context.Context, key string, ttl time.Duration, owner string) error
	// Snapshot returns a reader for the current state, used for persistence/recovery.
	Snapshot(ctx context.Context) (io.Reader, error)
}

// Membership defines the interface for cluster membership and leader election.
type Membership interface {
	IsLeader() bool
	Leader() (nodeID string, addr string)
	Join(nodeID, addr string) error
	// Watch subscribes to membership events.
	Watch(ctx context.Context) (<-chan MemberEvent, error)
}

type MemberEvent struct {
	Type   EventType
	NodeID string
	Addr   string
}

type EventType int

const (
	EventJoin EventType = iota
	EventLeave
	EventFail
)

// Limiter defines the interface for the rate limiting logic.
type Limiter interface {
	// Allow checks if the request is allowed. Must be non-blocking and low-latency.
	Allow(ctx context.Context, key string, n int) (allowed bool, remaining int64, err error)

	// Reserve reserves tokens for a duration.
	Reserve(ctx context.Context, key string, n int, ttl time.Duration) (leaseID string, allowed bool, err error)
}
