package membership

import (
	"context"
	"sync"
	"time"

	"github.com/SAMEER-40/adrlg/internal"
)

// SimpleRaft implements a simplified version of the Raft consensus algorithm
// for membership and leader election simulation.
type SimpleRaft struct {
	nodeID    string
	addr      string
	peers     map[string]string // nodeID -> addr
	isLeader  bool
	leaderID  string
	listeners []chan internal.MemberEvent
	mu        sync.RWMutex
}

// NewSimpleRaft creates a new SimpleRaft instance.
func NewSimpleRaft(nodeID, addr string) *SimpleRaft {
	r := &SimpleRaft{
		nodeID: nodeID,
		addr:   addr,
		peers:  make(map[string]string),
	}
	// Start election loop (simplified)
	go r.runElectionLoop()
	return r
}

// IsLeader returns true if this node is the leader.
func (r *SimpleRaft) IsLeader() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.isLeader
}

// Leader returns the current leader's ID and address.
func (r *SimpleRaft) Leader() (string, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.isLeader {
		return r.nodeID, r.addr
	}
	addr := r.peers[r.leaderID]
	return r.leaderID, addr
}

// Join adds a new member to the cluster.
func (r *SimpleRaft) Join(nodeID, addr string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.peers[nodeID] = addr
	r.notify(internal.MemberEvent{
		Type:   internal.EventJoin,
		NodeID: nodeID,
		Addr:   addr,
	})
	return nil
}

// Watch returns a channel to receive membership events.
func (r *SimpleRaft) Watch(ctx context.Context) (<-chan internal.MemberEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ch := make(chan internal.MemberEvent, 10)
	r.listeners = append(r.listeners, ch)
	return ch, nil
}

// runElectionLoop simulates leader election.
// In a real system, this would involve heartbeats and timeouts.
// Here, we just randomly pick a leader if none exists, or keep self as leader.
func (r *SimpleRaft) runElectionLoop() {
	ticker := time.NewTicker(1 * time.Second) // Fast tick for demo
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		if r.leaderID == "" {
			// No leader, elect self
			r.isLeader = true
			r.leaderID = r.nodeID
		}
		r.mu.Unlock()
	}
}

// notify sends events to all listeners.
func (r *SimpleRaft) notify(event internal.MemberEvent) {
	for _, ch := range r.listeners {
		select {
		case ch <- event:
		default:
			// Drop event if channel is full
		}
	}
}

// ForceLeader is a helper for testing to force a specific node to be leader.
func (r *SimpleRaft) ForceLeader(isLeader bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.isLeader = isLeader
	if isLeader {
		r.leaderID = r.nodeID
	} else {
		r.leaderID = ""
	}
}
