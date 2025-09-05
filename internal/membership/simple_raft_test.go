package membership

import (
	"context"
	"testing"
	"time"

	"github.com/SAMEER-40/adrlg/internal"
)

func TestSimpleRaft_LeaderElection(t *testing.T) {
	node := NewSimpleRaft("node1", "localhost:8080")

	// Wait for election loop to tick
	time.Sleep(1500 * time.Millisecond)

	if !node.IsLeader() {
		t.Errorf("expected node to elect itself as leader")
	}

	id, _ := node.Leader()
	if id != "node1" {
		t.Errorf("expected leader ID node1, got %s", id)
	}
}

func TestSimpleRaft_JoinAndWatch(t *testing.T) {
	node := NewSimpleRaft("node1", "localhost:8080")
	ctx := context.Background()

	ch, err := node.Watch(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Join a new member
	node.Join("node2", "localhost:8081")

	select {
	case event := <-ch:
		if event.Type != internal.EventJoin {
			t.Errorf("expected EventJoin, got %v", event.Type)
		}
		if event.NodeID != "node2" {
			t.Errorf("expected node2, got %s", event.NodeID)
		}
	case <-time.After(1 * time.Second):
		t.Errorf("timeout waiting for join event")
	}
}
