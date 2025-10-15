package control

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/prometheus/client_golang/prometheus"

	pb "github.com/SAMEER-40/adrlg/api/gen/v1"
	"github.com/SAMEER-40/adrlg/internal"
	"github.com/SAMEER-40/adrlg/internal/engine"
	"github.com/SAMEER-40/adrlg/internal/observability"
)

// QuotaAllocator is responsible for partitioning global quotas among active nodes.
type QuotaAllocator struct {
	membership   internal.Membership
	storage      internal.Storage
	globalLimits map[string]int64 // Key -> Total Limit (e.g., "api_v1" -> 1000)
	ewmaTrackers map[string]*engine.EWMA
	lastUsage    map[string]int64

	// Multi-region fields
	globalUsage map[string]int64 // Key -> Aggregate usage across all regions
	syncPeers   []string         // List of peer Control Plane addresses
}

// NewQuotaAllocator creates a new QuotaAllocator.
func NewQuotaAllocator(m internal.Membership, s internal.Storage, limits map[string]int64, peers []string) *QuotaAllocator {
	return &QuotaAllocator{
		membership:   m,
		storage:      s,
		globalLimits: limits,
		ewmaTrackers: make(map[string]*engine.EWMA),
		lastUsage:    make(map[string]int64),
		globalUsage:  make(map[string]int64),
		syncPeers:    peers,
	}
}

// Run starts the allocator loop.
func (qa *QuotaAllocator) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second) // Rebalance interval
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if qa.membership.IsLeader() {
				if err := qa.rebalance(ctx); err != nil {
					log.Printf("Error rebalancing quotas: %v", err)
				}
				// Gossip usage to peers
				qa.gossipLoop(ctx)
			}
		}
	}
}

// gossipLoop pushes local usage to peers.
func (qa *QuotaAllocator) gossipLoop(ctx context.Context) {
	if len(qa.syncPeers) == 0 {
		return
	}

	// 1. Collect local usage
	localUsage := make(map[string]int64)
	for key := range qa.globalLimits {
		// Sum usage from all local dataplanes (simplified: just dataplane-1)
		usageKey := fmt.Sprintf("usage:%s:dataplane-1", key)
		val, _ := qa.storage.Get(ctx, usageKey)
		localUsage[key] = val
	}

	// 2. Send to peers
	for _, peerAddr := range qa.syncPeers {
		go func(addr string) {
			// Connect to peer
			conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Printf("Failed to connect to peer %s: %v", addr, err)
				return
			}
			defer conn.Close()

			client := pb.NewADRLGClient(conn)
			req := &pb.UsageReport{
				NodeId:    "control-plane-1", // TODO: Make dynamic
				Usage:     localUsage,
				Timestamp: time.Now().Unix(),
			}

			// Call SyncUsage
			resp, err := client.SyncUsage(context.Background(), req)
			if err != nil {
				log.Printf("Failed to sync with peer %s: %v", addr, err)
				return
			}

			// Update global usage from peer response
			qa.updateGlobalUsage(resp.Usage)
		}(peerAddr)
	}
}

func (qa *QuotaAllocator) updateGlobalUsage(peerUsage map[string]int64) {
	// For MVP, just log it. Real implementation would aggregate.
	log.Printf("[Gossip] Received peer usage: %v", peerUsage)
}

// rebalance calculates per-node limits and writes them to storage.
func (qa *QuotaAllocator) rebalance(ctx context.Context) error {
	timer := prometheus.NewTimer(observability.RebalanceDuration)
	defer timer.ObserveDuration()

	// 1. Get active nodes (simplified)
	nodeCount := int64(1)

	for key, globalLimit := range qa.globalLimits {
		// 1. Calculate Usage Rate
		usageKey := fmt.Sprintf("usage:%s:dataplane-1", key)
		currentUsage, _ := qa.storage.Get(ctx, usageKey)

		// Record Usage Metric
		observability.QuotaUsage.WithLabelValues(key, "dataplane-1").Set(float64(currentUsage))

		delta := currentUsage - qa.lastUsage[key]
		if delta < 0 {
			delta = 0
		}
		qa.lastUsage[key] = currentUsage

		// Rate per second (interval is 2s)
		rate := float64(delta) / 2.0

		// 2. Smooth with EWMA
		if _, ok := qa.ewmaTrackers[key]; !ok {
			qa.ewmaTrackers[key] = engine.NewEWMA(0.5)
		}
		qa.ewmaTrackers[key].Add(rate)
		smoothedRate := qa.ewmaTrackers[key].Value()

		// 3. AIMD (Adaptive Logic)
		utilization := smoothedRate / float64(globalLimit)

		if utilization > 0.8 {
			// Additive Increase
			newLimit := int64(float64(globalLimit) * 1.2)
			qa.globalLimits[key] = newLimit
			globalLimit = newLimit
			log.Printf("[ControlPlane] High Load (%.2f): Increased limit for %s to %d", utilization, key, newLimit)
		} else if utilization < 0.2 && globalLimit > 100 {
			// Multiplicative Decrease
			newLimit := int64(float64(globalLimit) * 0.9)
			qa.globalLimits[key] = newLimit
			globalLimit = newLimit
			log.Printf("[ControlPlane] Low Load (%.2f): Decreased limit for %s to %d", utilization, key, newLimit)
		}

		// Record Global Limit Metric
		observability.GlobalLimit.WithLabelValues(key).Set(float64(globalLimit))

		// Simple fair share
		limitPerNode := globalLimit / nodeCount
		if limitPerNode < 1 {
			limitPerNode = 1
		}

		// Write to storage: "quota:<key>:limit"
		storageKey := fmt.Sprintf("quota:%s:limit", key)
		if err := qa.storage.Set(ctx, storageKey, limitPerNode); err != nil {
			return err
		}

		log.Printf("[ControlPlane] Rebalancing %s: Global=%d, Nodes=%d, PerNode=%d", key, globalLimit, nodeCount, limitPerNode)
	}
	return nil
}
