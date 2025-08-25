package adrlgv1

import (
	"context"

	"google.golang.org/grpc"
)

// --- Messages ---

type CheckRequest struct {
	Key    string            `protobuf:"bytes,1,opt,name=key,proto3" json:"key,omitempty"`
	Tokens int32             `protobuf:"varint,2,opt,name=tokens,proto3" json:"tokens,omitempty"`
	Labels map[string]string `protobuf:"bytes,3,rep,name=labels,proto3" json:"labels,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}

type CheckResponse struct {
	Allowed      bool   `protobuf:"varint,1,opt,name=allowed,proto3" json:"allowed,omitempty"`
	Remaining    int64  `protobuf:"varint,2,opt,name=remaining,proto3" json:"remaining,omitempty"`
	Reason       string `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	RetryAfterMs int64  `protobuf:"varint,4,opt,name=retry_after_ms,json=retryAfterMs,proto3" json:"retry_after_ms,omitempty"`
}

type ReserveRequest struct {
	Key    string `protobuf:"bytes,1,opt,name=key,proto3" json:"key,omitempty"`
	Tokens int32  `protobuf:"varint,2,opt,name=tokens,proto3" json:"tokens,omitempty"`
	TtlMs  int64  `protobuf:"varint,3,opt,name=ttl_ms,json=ttlMs,proto3" json:"ttl_ms,omitempty"`
}

type ReserveResponse struct {
	LeaseId string `protobuf:"bytes,1,opt,name=lease_id,json=leaseId,proto3" json:"lease_id,omitempty"`
	Allowed bool   `protobuf:"varint,2,opt,name=allowed,proto3" json:"allowed,omitempty"`
	Error   string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

type UsageReport struct {
	NodeId    string           `protobuf:"bytes,1,opt,name=node_id,json=nodeId,proto3" json:"node_id,omitempty"`
	Usage     map[string]int64 `protobuf:"bytes,2,rep,name=usage,proto3" json:"usage,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"varint,2,opt,name=value,proto3"`
	Timestamp int64            `protobuf:"varint,3,opt,name=timestamp,proto3" json:"timestamp,omitempty"`
}

type Ack struct {
	Success bool   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	Message string `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
}

type QuotaConfig struct {
	ConfigVersion string           `protobuf:"bytes,1,opt,name=config_version,json=configVersion,proto3" json:"config_version,omitempty"`
	Quotas        map[string]int64 `protobuf:"bytes,2,rep,name=quotas,proto3" json:"quotas,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"varint,2,opt,name=value,proto3"`
}

type HealthRequest struct{}

type HealthResponse struct {
	Status  string `protobuf:"bytes,1,opt,name=status,proto3" json:"status,omitempty"`
	Version string `protobuf:"bytes,2,opt,name=version,proto3" json:"version,omitempty"`
}

// --- Proto Message Implementation ---

func (*CheckRequest) ProtoMessage()  {}
func (*CheckRequest) Reset()         {}
func (*CheckRequest) String() string { return "CheckRequest" }

func (*CheckResponse) ProtoMessage()  {}
func (*CheckResponse) Reset()         {}
func (*CheckResponse) String() string { return "CheckResponse" }

func (*ReserveRequest) ProtoMessage()  {}
func (*ReserveRequest) Reset()         {}
func (*ReserveRequest) String() string { return "ReserveRequest" }

func (*ReserveResponse) ProtoMessage()  {}
func (*ReserveResponse) Reset()         {}
func (*ReserveResponse) String() string { return "ReserveResponse" }

func (*UsageReport) ProtoMessage()  {}
func (*UsageReport) Reset()         {}
func (*UsageReport) String() string { return "UsageReport" }

func (*Ack) ProtoMessage()  {}
func (*Ack) Reset()         {}
func (*Ack) String() string { return "Ack" }

func (*QuotaConfig) ProtoMessage()  {}
func (*QuotaConfig) Reset()         {}
func (*QuotaConfig) String() string { return "QuotaConfig" }

func (*HealthRequest) ProtoMessage()  {}
func (*HealthRequest) Reset()         {}
func (*HealthRequest) String() string { return "HealthRequest" }

func (*HealthResponse) ProtoMessage()  {}
func (*HealthResponse) Reset()         {}
func (*HealthResponse) String() string { return "HealthResponse" }

// --- Server Interface ---

type ADRLGServer interface {
	CheckRate(context.Context, *CheckRequest) (*CheckResponse, error)
	ReserveTokens(context.Context, *ReserveRequest) (*ReserveResponse, error)
	ReportUsage(context.Context, *UsageReport) (*Ack, error)
	UpdateQuota(context.Context, *QuotaConfig) (*Ack, error)
	Health(context.Context, *HealthRequest) (*HealthResponse, error)
	SyncUsage(context.Context, *UsageReport) (*UsageReport, error)
}

// --- Client Interface ---

type ADRLGClient interface {
	CheckRate(ctx context.Context, in *CheckRequest, opts ...grpc.CallOption) (*CheckResponse, error)
	ReserveTokens(ctx context.Context, in *ReserveRequest, opts ...grpc.CallOption) (*ReserveResponse, error)
	ReportUsage(ctx context.Context, in *UsageReport, opts ...grpc.CallOption) (*Ack, error)
	UpdateQuota(ctx context.Context, in *QuotaConfig, opts ...grpc.CallOption) (*Ack, error)
	Health(ctx context.Context, in *HealthRequest, opts ...grpc.CallOption) (*HealthResponse, error)
	SyncUsage(ctx context.Context, in *UsageReport, opts ...grpc.CallOption) (*UsageReport, error)
}

type adrlgClient struct {
	cc grpc.ClientConnInterface
}

func NewADRLGClient(cc grpc.ClientConnInterface) ADRLGClient {
	return &adrlgClient{cc}
}

func (c *adrlgClient) CheckRate(ctx context.Context, in *CheckRequest, opts ...grpc.CallOption) (*CheckResponse, error) {
	out := new(CheckResponse)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/CheckRate", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adrlgClient) ReserveTokens(ctx context.Context, in *ReserveRequest, opts ...grpc.CallOption) (*ReserveResponse, error) {
	out := new(ReserveResponse)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/ReserveTokens", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adrlgClient) ReportUsage(ctx context.Context, in *UsageReport, opts ...grpc.CallOption) (*Ack, error) {
	out := new(Ack)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/ReportUsage", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adrlgClient) UpdateQuota(ctx context.Context, in *QuotaConfig, opts ...grpc.CallOption) (*Ack, error) {
	out := new(Ack)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/UpdateQuota", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adrlgClient) Health(ctx context.Context, in *HealthRequest, opts ...grpc.CallOption) (*HealthResponse, error) {
	out := new(HealthResponse)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/Health", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adrlgClient) SyncUsage(ctx context.Context, in *UsageReport, opts ...grpc.CallOption) (*UsageReport, error) {
	out := new(UsageReport)
	err := c.cc.Invoke(ctx, "/adrlg.v1.ADRLG/SyncUsage", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// --- Registration ---

func RegisterADRLGServer(s *grpc.Server, srv ADRLGServer) {
	// In a real generated file, this would register the service description.
	// For this manual stub, we can't easily register with the real gRPC server
	// without the ServiceDesc.
	// However, we can implement a minimal ServiceDesc here.
	s.RegisterService(&_ADRLG_serviceDesc, srv)
}

// --- Service Description (Boilerplate) ---

var _ADRLG_serviceDesc = grpc.ServiceDesc{
	ServiceName: "adrlg.v1.ADRLG",
	HandlerType: (*ADRLGServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CheckRate",
			Handler:    _ADRLG_CheckRate_Handler,
		},
		{
			MethodName: "ReserveTokens",
			Handler:    _ADRLG_ReserveTokens_Handler,
		},
		{
			MethodName: "ReportUsage",
			Handler:    _ADRLG_ReportUsage_Handler,
		},
		{
			MethodName: "UpdateQuota",
			Handler:    _ADRLG_UpdateQuota_Handler,
		},
		{
			MethodName: "Health",
			Handler:    _ADRLG_Health_Handler,
		},
		{
			MethodName: "SyncUsage",
			Handler:    _ADRLG_SyncUsage_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "adrlg.proto",
}

func _ADRLG_CheckRate_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CheckRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).CheckRate(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/CheckRate",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).CheckRate(ctx, req.(*CheckRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ADRLG_ReserveTokens_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReserveRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).ReserveTokens(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/ReserveTokens",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).ReserveTokens(ctx, req.(*ReserveRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ADRLG_ReportUsage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UsageReport)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).ReportUsage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/ReportUsage",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).ReportUsage(ctx, req.(*UsageReport))
	}
	return interceptor(ctx, in, info, handler)
}

func _ADRLG_UpdateQuota_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(QuotaConfig)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).UpdateQuota(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/UpdateQuota",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).UpdateQuota(ctx, req.(*QuotaConfig))
	}
	return interceptor(ctx, in, info, handler)
}

func _ADRLG_Health_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(HealthRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).Health(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/Health",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).Health(ctx, req.(*HealthRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ADRLG_SyncUsage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UsageReport)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ADRLGServer).SyncUsage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/adrlg.v1.ADRLG/SyncUsage",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ADRLGServer).SyncUsage(ctx, req.(*UsageReport))
	}
	return interceptor(ctx, in, info, handler)
}
