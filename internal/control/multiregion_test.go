package control

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"

	pb "github.com/SAMEER-40/adrlg/api/gen/v1"
	"github.com/SAMEER-40/adrlg/internal/membership"
	"github.com/SAMEER-40/adrlg/internal/storage"
)

// mockControlPlaneServer implements SyncUsage for testing.
type mockControlPlaneServer struct {
	receivedUsage map[string]int64
}

func (s *mockControlPlaneServer) CheckRate(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	return nil, nil
}
func (s *mockControlPlaneServer) ReserveTokens(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	return nil, nil
}
func (s *mockControlPlaneServer) ReportUsage(ctx context.Context, req *pb.UsageReport) (*pb.Ack, error) {
	return nil, nil
}
func (s *mockControlPlaneServer) UpdateQuota(ctx context.Context, req *pb.QuotaConfig) (*pb.Ack, error) {
	return nil, nil
}
func (s *mockControlPlaneServer) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return nil, nil
}

func (s *mockControlPlaneServer) SyncUsage(ctx context.Context, req *pb.UsageReport) (*pb.UsageReport, error) {
	fmt.Printf("[TEST SERVER] Received SyncUsage: %v\n", req.Usage)
	s.receivedUsage = req.Usage
	return &pb.UsageReport{
		NodeId: "peer-1",
		Usage:  map[string]int64{"api_v1": 500}, // Peer reports 500 usage
	}, nil
}

func TestMultiRegion_Gossip(t *testing.T) {
	// 1. Start a mock peer Control Plane
	lis, err := net.Listen("tcp", ":0") // Random port
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	peerAddr := lis.Addr().String()

	mockPeer := &mockControlPlaneServer{}
	s := grpc.NewServer()
	pb.RegisterADRLGServer(s, mockPeer)
	go s.Serve(lis)
	defer s.Stop()

	// 2. Setup Local Allocator
	mem := membership.NewSimpleRaft("local-1", "localhost:0")
	mem.ForceLeader(true)
	store := storage.NewInMemoryStorage()

	// Set some local usage
	store.Set(context.Background(), "usage:api_v1:dataplane-1", 100)

	limits := map[string]int64{"api_v1": 1000}
	peers := []string{peerAddr}
	allocator := NewQuotaAllocator(mem, store, limits, peers)

	// 3. Run Gossip Loop once
	// We can't call gossipLoop directly as it's private.
	// But we can run the allocator in a goroutine and wait, or export gossipLoop for test.
	// Let's rely on Run() and wait a bit.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go allocator.Run(ctx)

	// Wait for gossip (interval is 2s)
	time.Sleep(3 * time.Second)

	// 4. Verify Peer Received Usage
	if val, ok := mockPeer.receivedUsage["api_v1"]; !ok || val != 100 {
		t.Errorf("Peer did not receive correct usage. Want 100, got %v", mockPeer.receivedUsage)
	}
}
