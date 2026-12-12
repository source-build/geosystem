package systempb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	RoleManage_GetRoleInfoById_FullMethodName    = "/pb.RoleManage/getRoleInfoById"
	RoleManage_GetRoleInfoByAlias_FullMethodName = "/pb.RoleManage/getRoleInfoByAlias"
	RoleManage_GetRolesById_FullMethodName       = "/pb.RoleManage/getRolesById"
	RoleManage_CheckRoleExist_FullMethodName     = "/pb.RoleManage/checkRoleExist"
)

type RoleManageClient interface {
	GetRoleInfoById(ctx context.Context, in *CommonRoleIdRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error)
	GetRoleInfoByAlias(ctx context.Context, in *CommonRoleAliasRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error)
	GetRolesById(ctx context.Context, in *CommonRoleIdRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error)
	CheckRoleExist(ctx context.Context, in *CheckRoleExistRequest, opts ...grpc.CallOption) (*CheckRoleExistResponse, error)
}

type roleManageClient struct {
	cc grpc.ClientConnInterface
}

func NewRoleManageClient(cc grpc.ClientConnInterface) RoleManageClient {
	return &roleManageClient{cc}
}

func (c *roleManageClient) GetRoleInfoById(ctx context.Context, in *CommonRoleIdRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonRoleManageResponse)
	err := c.cc.Invoke(ctx, RoleManage_GetRoleInfoById_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *roleManageClient) GetRoleInfoByAlias(ctx context.Context, in *CommonRoleAliasRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonRoleManageResponse)
	err := c.cc.Invoke(ctx, RoleManage_GetRoleInfoByAlias_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *roleManageClient) GetRolesById(ctx context.Context, in *CommonRoleIdRequest, opts ...grpc.CallOption) (*CommonRoleManageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonRoleManageResponse)
	err := c.cc.Invoke(ctx, RoleManage_GetRolesById_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *roleManageClient) CheckRoleExist(ctx context.Context, in *CheckRoleExistRequest, opts ...grpc.CallOption) (*CheckRoleExistResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CheckRoleExistResponse)
	err := c.cc.Invoke(ctx, RoleManage_CheckRoleExist_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type RoleManageServer interface {
	GetRoleInfoById(context.Context, *CommonRoleIdRequest) (*CommonRoleManageResponse, error)
	GetRoleInfoByAlias(context.Context, *CommonRoleAliasRequest) (*CommonRoleManageResponse, error)
	GetRolesById(context.Context, *CommonRoleIdRequest) (*CommonRoleManageResponse, error)
	CheckRoleExist(context.Context, *CheckRoleExistRequest) (*CheckRoleExistResponse, error)
	mustEmbedUnimplementedRoleManageServer()
}

type UnimplementedRoleManageServer struct{}

func (UnimplementedRoleManageServer) GetRoleInfoById(context.Context, *CommonRoleIdRequest) (*CommonRoleManageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetRoleInfoById not implemented")
}
func (UnimplementedRoleManageServer) GetRoleInfoByAlias(context.Context, *CommonRoleAliasRequest) (*CommonRoleManageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetRoleInfoByAlias not implemented")
}
func (UnimplementedRoleManageServer) GetRolesById(context.Context, *CommonRoleIdRequest) (*CommonRoleManageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetRolesById not implemented")
}
func (UnimplementedRoleManageServer) CheckRoleExist(context.Context, *CheckRoleExistRequest) (*CheckRoleExistResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CheckRoleExist not implemented")
}
func (UnimplementedRoleManageServer) mustEmbedUnimplementedRoleManageServer() {}
func (UnimplementedRoleManageServer) testEmbeddedByValue()                    {}

type UnsafeRoleManageServer interface {
	mustEmbedUnimplementedRoleManageServer()
}

func RegisterRoleManageServer(s grpc.ServiceRegistrar, srv RoleManageServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&RoleManage_ServiceDesc, srv)
}

func _RoleManage_GetRoleInfoById_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CommonRoleIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoleManageServer).GetRoleInfoById(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoleManage_GetRoleInfoById_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoleManageServer).GetRoleInfoById(ctx, req.(*CommonRoleIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _RoleManage_GetRoleInfoByAlias_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CommonRoleAliasRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoleManageServer).GetRoleInfoByAlias(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoleManage_GetRoleInfoByAlias_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoleManageServer).GetRoleInfoByAlias(ctx, req.(*CommonRoleAliasRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _RoleManage_GetRolesById_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CommonRoleIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoleManageServer).GetRolesById(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoleManage_GetRolesById_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoleManageServer).GetRolesById(ctx, req.(*CommonRoleIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _RoleManage_CheckRoleExist_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CheckRoleExistRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RoleManageServer).CheckRoleExist(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RoleManage_CheckRoleExist_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RoleManageServer).CheckRoleExist(ctx, req.(*CheckRoleExistRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var RoleManage_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.RoleManage",
	HandlerType: (*RoleManageServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "getRoleInfoById",
			Handler:    _RoleManage_GetRoleInfoById_Handler,
		},
		{
			MethodName: "getRoleInfoByAlias",
			Handler:    _RoleManage_GetRoleInfoByAlias_Handler,
		},
		{
			MethodName: "getRolesById",
			Handler:    _RoleManage_GetRolesById_Handler,
		},
		{
			MethodName: "checkRoleExist",
			Handler:    _RoleManage_CheckRoleExist_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "role_manage.proto",
}
