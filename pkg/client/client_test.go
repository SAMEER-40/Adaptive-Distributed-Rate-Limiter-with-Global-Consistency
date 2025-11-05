package client

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/SAMEER-40/adrlg/api/gen/v1"
)

// mockServer implements ADRLGServer for testing.
type mockServer struct{}

func (s *mockServer) CheckRate(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	if req.Key == "allowed" {
		return &pb.CheckResponse{Allowed: true, Remaining: 10}, nil
	}
	return &pb.CheckResponse{Allowed: false, Remaining: 0}, nil
}

func (s *mockServer) ReserveTokens(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	return nil, nil
}
func (s *mockServer) ReportUsage(ctx context.Context, req *pb.UsageReport) (*pb.Ack, error) {
	return nil, nil
}
func (s *mockServer) UpdateQuota(ctx context.Context, req *pb.QuotaConfig) (*pb.Ack, error) {
	return nil, nil
}
func (s *mockServer) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return nil, nil
}
func (s *mockServer) SyncUsage(ctx context.Context, req *pb.UsageReport) (*pb.UsageReport, error) {
	return nil, nil
}

func TestClient_Allow(t *testing.T) {
	// 1. Setup in-memory gRPC server
	lis := bufconn.Listen(1024 * 1024)
	s := grpc.NewServer()
	pb.RegisterADRLGServer(s, &mockServer{})
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// 2. Setup Client with custom dialer
	dialer := func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}

	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(dialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}
	defer conn.Close()

	client := &Client{
		conn:       conn,
		grpcClient: pb.NewADRLGClient(conn),
	}

	// 3. Test Allow
	ctx := context.Background()

	// Case 1: Allowed
	allowed, err := client.Allow(ctx, "allowed", 1)
	if err != nil {
		t.Fatalf("Allow failed: %v", err)
	}
	if !allowed {
		t.Errorf("expected allowed=true")
	}

	// Case 2: Denied
	allowed, err = client.Allow(ctx, "denied", 1)
	if err != nil {
		t.Fatalf("Allow failed: %v", err)
	}
	if allowed {
		t.Errorf("expected allowed=false")
	}
}
