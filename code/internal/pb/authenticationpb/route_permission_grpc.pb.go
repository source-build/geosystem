package authenticationpb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	RoutePermission_Enforce_FullMethodName        = "/pb.RoutePermission/Enforce"
	RoutePermission_DistributeRole_FullMethodName = "/pb.RoutePermission/DistributeRole"
)

type RoutePermissionClient interface {
	Enforce(ctx context.Context, in *EnforceRequest, opts ...grpc.CallOption) (*EnforceResponse, error)
	DistributeRole(ctx context.Context, in *DistributeRoleRequest, opts ...grpc.CallOption) (*RoutePerMissionResponse, error)
}

type routePermissionClient struct {
	cc grpc.ClientConnInterface
}

func NewRoutePermissionClient(cc grpc.ClientConnInterface) RoutePermissionClient {
	return &routePermissionClient{cc}
}

func (c *routePermissionClient) Enforce(ctx context.Context, in *EnforceRequest, opts ...grpc.CallOption) (*EnforceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(EnforceResponse)
	err := c.cc.Invoke(ctx, RoutePermission_Enforce_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *routePermissionClient) DistributeRole(ctx context.Context, in *DistributeRoleRequest, opts ...grpc.CallOption) (*RoutePerMissionResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RoutePerMissionResponse)
	err := c.cc.Invoke(ctx, RoutePermission_DistributeRole_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type RoutePermissionServer interface {
	Enforce(context.Context, *EnforceRequest) (*EnforceResponse, error)
	DistributeRole(context.Context, *DistributeRoleRequest) (*RoutePerMissionResponse, error)
	mustEmbedUnimplementedRoutePermissionServer()
}

type UnimplementedRoutePermissionServer struct{}

func (UnimplementedRoutePermissionServer) Enforce(context.Context, *EnforceRequest) (*EnforceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method Enforce not implemented")
}
func (UnimplementedRoutePermissionServer) DistributeRole(context.Context, *DistributeRoleRequest) (*RoutePerMissionResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DistributeRole not implemented")
}
func (UnimplementedRoutePermissionServer) mustEmbedUnimplementedRoutePermissionServer() {}
func (UnimplementedRoutePermissionServer) testEmbeddedByValue()                         {}

type UnsafeRoutePermissionServer interface {
	mustEmbedUnimplementedRoutePermissionServer()
}

func RegisterRoutePermissionServer(s grpc.ServiceRegistrar, srv RoutePermissionServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&RoutePermission_ServiceDesc, srv)
}

func _RoutePermission_Enforce_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EnforceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoutePermissionServer).Enforce(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoutePermission_Enforce_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoutePermissionServer).Enforce(ctx, req.(*EnforceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _RoutePermission_DistributeRole_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DistributeRoleRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoutePermissionServer).DistributeRole(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoutePermission_DistributeRole_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoutePermissionServer).DistributeRole(ctx, req.(*DistributeRoleRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var RoutePermission_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.RoutePermission",
	HandlerType: (*RoutePermissionServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Enforce",
			Handler:    _RoutePermission_Enforce_Handler,
		},
		{
			MethodName: "DistributeRole",
			Handler:    _RoutePermission_DistributeRole_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "route_permission.proto",
}
