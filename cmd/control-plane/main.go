package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"net/http"

	"google.golang.org/grpc"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	pb "github.com/SAMEER-40/adrlg/api/gen/v1"
	"github.com/SAMEER-40/adrlg/internal"
	"github.com/SAMEER-40/adrlg/internal/control"
	"github.com/SAMEER-40/adrlg/internal/membership"
	"github.com/SAMEER-40/adrlg/internal/storage"
)

// server implements the ADRLGServer interface.
type server struct {
	storage internal.Storage
}

// CheckRate is not implemented by Control Plane (it's a Data Plane function).
func (s *server) CheckRate(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	return nil, fmt.Errorf("CheckRate not implemented on Control Plane")
}

// ReserveTokens is not implemented by Control Plane.
func (s *server) ReserveTokens(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	return nil, fmt.Errorf("ReserveTokens not implemented on Control Plane")
}

// ReportUsage receives usage reports from Data Plane nodes.
func (s *server) ReportUsage(ctx context.Context, req *pb.UsageReport) (*pb.Ack, error) {
	// Store usage metrics
	for key, usage := range req.Usage {
		usageKey := fmt.Sprintf("usage:%s:%s", key, req.NodeId)
		// We add to the existing usage
		if _, err := s.storage.Increment(ctx, usageKey, usage); err != nil {
			return &pb.Ack{Success: false, Message: err.Error()}, nil
		}
	}
	return &pb.Ack{Success: true}, nil
}

// UpdateQuota allows admins to update global quotas.
func (s *server) UpdateQuota(ctx context.Context, req *pb.QuotaConfig) (*pb.Ack, error) {
	// In a real system, this would update the QuotaAllocator's config.
	// For MVP, we just write to storage where Allocator might pick it up.
	for key, limit := range req.Quotas {
		// Store global limit
		storageKey := fmt.Sprintf("config:quota:%s", key)
		if err := s.storage.Set(ctx, storageKey, limit); err != nil {
			return &pb.Ack{Success: false, Message: err.Error()}, nil
		}
		log.Printf("[ControlPlane] Updated global quota for %s to %d", key, limit)
	}
	return &pb.Ack{Success: true}, nil
}

// Health check.
func (s *server) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{Status: "SERVING", Version: "v0.1"}, nil
}

// SyncUsage exchanges usage data with other Control Planes.
func (s *server) SyncUsage(ctx context.Context, req *pb.UsageReport) (*pb.UsageReport, error) {
	// Placeholder for now
	return &pb.UsageReport{NodeId: "control-plane-1", Usage: map[string]int64{}}, nil
}

func main() {
	fmt.Println("Starting ADRLG Control Plane...")

	// 0. Start Metrics Server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Metrics server listening on :9090")
		log.Fatal(http.ListenAndServe(":9090", nil))
	}()

	// 1. Initialize Storage
	// Use FileStorage for shared state in local dev
	store := storage.NewFileStorage("adrlg_data.json")

	// 2. Initialize Membership (Simulated)
	mem := membership.NewSimpleRaft("control-1", "localhost:8080")

	// 3. Initialize Quota Allocator
	// Initial limits
	limits := map[string]int64{"api_v1": 1000}
	peers := []string{} // No peers for now
	allocator := control.NewQuotaAllocator(mem, store, limits, peers)
	go allocator.Run(context.Background())

	// 4. Start gRPC Server
	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterADRLGServer(grpcServer, &server{storage: store})

	log.Printf("Control Plane listening on :8080")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
