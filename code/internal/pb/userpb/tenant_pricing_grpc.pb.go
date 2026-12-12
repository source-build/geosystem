package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	TenantPricing_GetTenantPricing_FullMethodName      = "/pb.TenantPricing/GetTenantPricing"
	TenantPricing_GetAllTenantPricing_FullMethodName   = "/pb.TenantPricing/GetAllTenantPricing"
	TenantPricing_GetTenantPricingBatch_FullMethodName = "/pb.TenantPricing/GetTenantPricingBatch"
)

type TenantPricingClient interface {
	GetTenantPricing(ctx context.Context, in *GetTenantPricingRequest, opts ...grpc.CallOption) (*GetTenantPricingResponse, error)
	GetAllTenantPricing(ctx context.Context, in *GetAllTenantPricingRequest, opts ...grpc.CallOption) (*GetAllTenantPricingResponse, error)
	GetTenantPricingBatch(ctx context.Context, in *GetTenantPricingBatchRequest, opts ...grpc.CallOption) (*GetTenantPricingBatchResponse, error)
}

type tenantPricingClient struct {
	cc grpc.ClientConnInterface
}

func NewTenantPricingClient(cc grpc.ClientConnInterface) TenantPricingClient {
	return &tenantPricingClient{cc}
}

func (c *tenantPricingClient) GetTenantPricing(ctx context.Context, in *GetTenantPricingRequest, opts ...grpc.CallOption) (*GetTenantPricingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetTenantPricingResponse)
	err := c.cc.Invoke(ctx, TenantPricing_GetTenantPricing_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantPricingClient) GetAllTenantPricing(ctx context.Context, in *GetAllTenantPricingRequest, opts ...grpc.CallOption) (*GetAllTenantPricingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetAllTenantPricingResponse)
	err := c.cc.Invoke(ctx, TenantPricing_GetAllTenantPricing_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantPricingClient) GetTenantPricingBatch(ctx context.Context, in *GetTenantPricingBatchRequest, opts ...grpc.CallOption) (*GetTenantPricingBatchResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetTenantPricingBatchResponse)
	err := c.cc.Invoke(ctx, TenantPricing_GetTenantPricingBatch_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type TenantPricingServer interface {
	GetTenantPricing(context.Context, *GetTenantPricingRequest) (*GetTenantPricingResponse, error)
	GetAllTenantPricing(context.Context, *GetAllTenantPricingRequest) (*GetAllTenantPricingResponse, error)
	GetTenantPricingBatch(context.Context, *GetTenantPricingBatchRequest) (*GetTenantPricingBatchResponse, error)
	mustEmbedUnimplementedTenantPricingServer()
}

type UnimplementedTenantPricingServer struct{}

func (UnimplementedTenantPricingServer) GetTenantPricing(context.Context, *GetTenantPricingRequest) (*GetTenantPricingResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTenantPricing not implemented")
}
func (UnimplementedTenantPricingServer) GetAllTenantPricing(context.Context, *GetAllTenantPricingRequest) (*GetAllTenantPricingResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetAllTenantPricing not implemented")
}
func (UnimplementedTenantPricingServer) GetTenantPricingBatch(context.Context, *GetTenantPricingBatchRequest) (*GetTenantPricingBatchResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTenantPricingBatch not implemented")
}
func (UnimplementedTenantPricingServer) mustEmbedUnimplementedTenantPricingServer() {}
func (UnimplementedTenantPricingServer) testEmbeddedByValue()                       {}

type UnsafeTenantPricingServer interface {
	mustEmbedUnimplementedTenantPricingServer()
}

func RegisterTenantPricingServer(s grpc.ServiceRegistrar, srv TenantPricingServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&TenantPricing_ServiceDesc, srv)
}

func _TenantPricing_GetTenantPricing_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetTenantPricingRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantPricingServer).GetTenantPricing(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantPricing_GetTenantPricing_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantPricingServer).GetTenantPricing(ctx, req.(*GetTenantPricingRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantPricing_GetAllTenantPricing_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetAllTenantPricingRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantPricingServer).GetAllTenantPricing(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantPricing_GetAllTenantPricing_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantPricingServer).GetAllTenantPricing(ctx, req.(*GetAllTenantPricingRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantPricing_GetTenantPricingBatch_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetTenantPricingBatchRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantPricingServer).GetTenantPricingBatch(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantPricing_GetTenantPricingBatch_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantPricingServer).GetTenantPricingBatch(ctx, req.(*GetTenantPricingBatchRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var TenantPricing_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.TenantPricing",
	HandlerType: (*TenantPricingServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetTenantPricing",
			Handler:    _TenantPricing_GetTenantPricing_Handler,
		},
		{
			MethodName: "GetAllTenantPricing",
			Handler:    _TenantPricing_GetAllTenantPricing_Handler,
		},
		{
			MethodName: "GetTenantPricingBatch",
			Handler:    _TenantPricing_GetTenantPricingBatch_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "service/user/rpc/proto/tenant_pricing.proto",
}
