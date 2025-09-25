package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	pb "github.com/SAMEER-40/adrlg/api/gen/v1"
	"github.com/SAMEER-40/adrlg/internal"
	"github.com/SAMEER-40/adrlg/internal/limiter"
	"github.com/SAMEER-40/adrlg/internal/storage"
)

// server implements the ADRLGServer interface.
type server struct {
	limiter internal.Limiter
}

// CheckRate checks if a request is allowed.
func (s *server) CheckRate(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	allowed, remaining, err := s.limiter.Allow(ctx, req.Key, int(req.Tokens))
	if err != nil {
		return nil, err
	}
	return &pb.CheckResponse{
		Allowed:   allowed,
		Remaining: remaining,
	}, nil
}

// ReserveTokens reserves tokens.
func (s *server) ReserveTokens(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	// TODO: Implement reservation
	return nil, fmt.Errorf("not implemented")
}

// ReportUsage is not implemented by Data Plane (it sends reports, doesn't receive).
func (s *server) ReportUsage(ctx context.Context, req *pb.UsageReport) (*pb.Ack, error) {
	return nil, fmt.Errorf("ReportUsage not implemented on Data Plane")
}

// UpdateQuota is used by Control Plane to push updates (optional, if we use push model).
func (s *server) UpdateQuota(ctx context.Context, req *pb.QuotaConfig) (*pb.Ack, error) {
	// For MVP, we pull from storage, but we could implement push here.
	return &pb.Ack{Success: true}, nil
}

// Health check.
func (s *server) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{Status: "SERVING", Version: "v0.1"}, nil
}

// SyncUsage is not implemented on Data Plane.
func (s *server) SyncUsage(ctx context.Context, req *pb.UsageReport) (*pb.UsageReport, error) {
	return nil, status.Error(codes.Unimplemented, "SyncUsage not implemented on Data Plane")
}

func main() {
	fmt.Println("Starting ADRLG Dataplane...")

	// 0. Start Metrics Server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Metrics server listening on :9091")
		log.Fatal(http.ListenAndServe(":9091", nil))
	}()

	// 1. Initialize Storage
	// Use FileStorage for shared state in local dev
	store := storage.NewFileStorage("adrlg_data.json")

	// 2. Initialize Limiter
	localBucket := limiter.NewTokenBucket(10, 100)
	syncLimiter := limiter.NewSyncLimiter(localBucket, store, "dataplane-1")

	// 3. Start gRPC Server
	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterADRLGServer(grpcServer, &server{limiter: syncLimiter})

	log.Printf("Dataplane listening on :8081")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
