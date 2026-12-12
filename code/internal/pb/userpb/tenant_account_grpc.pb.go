package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	TenantAccount_CheckTenantBalance_FullMethodName    = "/pb.TenantAccount/CheckTenantBalance"
	TenantAccount_TenantPreDeduct_FullMethodName       = "/pb.TenantAccount/TenantPreDeduct"
	TenantAccount_ReturnTenantPreDeduct_FullMethodName = "/pb.TenantAccount/ReturnTenantPreDeduct"
	TenantAccount_DeductTenantFrozen_FullMethodName    = "/pb.TenantAccount/DeductTenantFrozen"
)

type TenantAccountClient interface {
	CheckTenantBalance(ctx context.Context, in *CheckTenantBalanceRequest, opts ...grpc.CallOption) (*CheckTenantBalanceResponse, error)
	TenantPreDeduct(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error)
	ReturnTenantPreDeduct(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error)
	DeductTenantFrozen(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error)
}

type tenantAccountClient struct {
	cc grpc.ClientConnInterface
}

func NewTenantAccountClient(cc grpc.ClientConnInterface) TenantAccountClient {
	return &tenantAccountClient{cc}
}

func (c *tenantAccountClient) CheckTenantBalance(ctx context.Context, in *CheckTenantBalanceRequest, opts ...grpc.CallOption) (*CheckTenantBalanceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CheckTenantBalanceResponse)
	err := c.cc.Invoke(ctx, TenantAccount_CheckTenantBalance_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantAccountClient) TenantPreDeduct(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(TenantPowerResponse)
	err := c.cc.Invoke(ctx, TenantAccount_TenantPreDeduct_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantAccountClient) ReturnTenantPreDeduct(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(TenantPowerResponse)
	err := c.cc.Invoke(ctx, TenantAccount_ReturnTenantPreDeduct_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *tenantAccountClient) DeductTenantFrozen(ctx context.Context, in *TenantPowerRequest, opts ...grpc.CallOption) (*TenantPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(TenantPowerResponse)
	err := c.cc.Invoke(ctx, TenantAccount_DeductTenantFrozen_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type TenantAccountServer interface {
	CheckTenantBalance(context.Context, *CheckTenantBalanceRequest) (*CheckTenantBalanceResponse, error)
	TenantPreDeduct(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error)
	ReturnTenantPreDeduct(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error)
	DeductTenantFrozen(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error)
	mustEmbedUnimplementedTenantAccountServer()
}

type UnimplementedTenantAccountServer struct{}

func (UnimplementedTenantAccountServer) CheckTenantBalance(context.Context, *CheckTenantBalanceRequest) (*CheckTenantBalanceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CheckTenantBalance not implemented")
}
func (UnimplementedTenantAccountServer) TenantPreDeduct(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method TenantPreDeduct not implemented")
}
func (UnimplementedTenantAccountServer) ReturnTenantPreDeduct(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReturnTenantPreDeduct not implemented")
}
func (UnimplementedTenantAccountServer) DeductTenantFrozen(context.Context, *TenantPowerRequest) (*TenantPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeductTenantFrozen not implemented")
}
func (UnimplementedTenantAccountServer) mustEmbedUnimplementedTenantAccountServer() {}
func (UnimplementedTenantAccountServer) testEmbeddedByValue()                       {}

type UnsafeTenantAccountServer interface {
	mustEmbedUnimplementedTenantAccountServer()
}

func RegisterTenantAccountServer(s grpc.ServiceRegistrar, srv TenantAccountServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&TenantAccount_ServiceDesc, srv)
}

func _TenantAccount_CheckTenantBalance_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CheckTenantBalanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantAccountServer).CheckTenantBalance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantAccount_CheckTenantBalance_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantAccountServer).CheckTenantBalance(ctx, req.(*CheckTenantBalanceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantAccount_TenantPreDeduct_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TenantPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantAccountServer).TenantPreDeduct(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantAccount_TenantPreDeduct_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantAccountServer).TenantPreDeduct(ctx, req.(*TenantPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantAccount_ReturnTenantPreDeduct_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TenantPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantAccountServer).ReturnTenantPreDeduct(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantAccount_ReturnTenantPreDeduct_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantAccountServer).ReturnTenantPreDeduct(ctx, req.(*TenantPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TenantAccount_DeductTenantFrozen_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TenantPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TenantAccountServer).DeductTenantFrozen(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TenantAccount_DeductTenantFrozen_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TenantAccountServer).DeductTenantFrozen(ctx, req.(*TenantPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var TenantAccount_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.TenantAccount",
	HandlerType: (*TenantAccountServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CheckTenantBalance",
			Handler:    _TenantAccount_CheckTenantBalance_Handler,
		},
		{
			MethodName: "TenantPreDeduct",
			Handler:    _TenantAccount_TenantPreDeduct_Handler,
		},
		{
			MethodName: "ReturnTenantPreDeduct",
			Handler:    _TenantAccount_ReturnTenantPreDeduct_Handler,
		},
		{
			MethodName: "DeductTenantFrozen",
			Handler:    _TenantAccount_DeductTenantFrozen_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "tenant_account.proto",
}
