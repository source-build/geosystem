package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	TenantInfo_ListNotificationTenants_FullMethodName = "/pb.TenantInfo/ListNotificationTenants"
	TenantInfo_BatchGetTenantInfo_FullMethodName      = "/pb.TenantInfo/BatchGetTenantInfo"
)

type TenantInfoClient interface {
	ListNotificationTenants(ctx context.Context, in *ListNotificationTenantsRequest, opts ...grpc.CallOption) (*ListNotificationTenantsResponse, error)
	BatchGetTenantInfo(ctx context.Context, in *BatchGetTenantInfoRequest, opts ...grpc.CallOption) (*TenantInfoByteResponse, error)
}

type tenantInfoClient struct {
	cc grpc.ClientConnInterface
}

func NewTenantInfoClient(cc grpc.ClientConnInterface) TenantInfoClient {
	return &tenantInfoClient{cc}
}

func (c *tenantInfoClient) ListNotificationTenants(ctx context.Context, in *ListNotificationTenantsRequest, opts ...grpc.CallOption) (*ListNotificationTenantsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListNotificationTenantsResponse)
	err := c.cc.Invoke(ctx, TenantInfo_ListNotificationTenants_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantInfoClient) BatchGetTenantInfo(ctx context.Context, in *BatchGetTenantInfoRequest, opts ...grpc.CallOption) (*TenantInfoByteResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(TenantInfoByteResponse)
	err := c.cc.Invoke(ctx, TenantInfo_BatchGetTenantInfo_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type TenantInfoServer interface {
	ListNotificationTenants(context.Context, *ListNotificationTenantsRequest) (*ListNotificationTenantsResponse, error)
	BatchGetTenantInfo(context.Context, *BatchGetTenantInfoRequest) (*TenantInfoByteResponse, error)
	mustEmbedUnimplementedTenantInfoServer()
}

type UnimplementedTenantInfoServer struct{}

func (UnimplementedTenantInfoServer) ListNotificationTenants(context.Context, *ListNotificationTenantsRequest) (*ListNotificationTenantsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListNotificationTenants not implemented")
}
func (UnimplementedTenantInfoServer) BatchGetTenantInfo(context.Context, *BatchGetTenantInfoRequest) (*TenantInfoByteResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method BatchGetTenantInfo not implemented")
}
func (UnimplementedTenantInfoServer) mustEmbedUnimplementedTenantInfoServer() {}
func (UnimplementedTenantInfoServer) testEmbeddedByValue()                    {}

type UnsafeTenantInfoServer interface {
	mustEmbedUnimplementedTenantInfoServer()
}

func RegisterTenantInfoServer(s grpc.ServiceRegistrar, srv TenantInfoServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&TenantInfo_ServiceDesc, srv)
}

func _TenantInfo_ListNotificationTenants_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListNotificationTenantsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantInfoServer).ListNotificationTenants(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantInfo_ListNotificationTenants_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantInfoServer).ListNotificationTenants(ctx, req.(*ListNotificationTenantsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantInfo_BatchGetTenantInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(BatchGetTenantInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantInfoServer).BatchGetTenantInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantInfo_BatchGetTenantInfo_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantInfoServer).BatchGetTenantInfo(ctx, req.(*BatchGetTenantInfoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var TenantInfo_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.TenantInfo",
	HandlerType: (*TenantInfoServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListNotificationTenants",
			Handler:    _TenantInfo_ListNotificationTenants_Handler,
		},
		{
			MethodName: "BatchGetTenantInfo",
			Handler:    _TenantInfo_BatchGetTenantInfo_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "tenant_info.proto",
}
