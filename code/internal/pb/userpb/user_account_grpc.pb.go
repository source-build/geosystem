package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	UserAccount_CheckBalance_FullMethodName             = "/pb.UserAccount/CheckBalance"
	UserAccount_GetBalance_FullMethodName               = "/pb.UserAccount/GetBalance"
	UserAccount_PreDeduct_FullMethodName                = "/pb.UserAccount/PreDeduct"
	UserAccount_ReturnPreDeduct_FullMethodName          = "/pb.UserAccount/ReturnPreDeduct"
	UserAccount_DeductFrozen_FullMethodName             = "/pb.UserAccount/DeductFrozen"
	UserAccount_FreezeTenantRefundPower_FullMethodName  = "/pb.UserAccount/FreezeTenantRefundPower"
	UserAccount_ReleaseTenantRefundPower_FullMethodName = "/pb.UserAccount/ReleaseTenantRefundPower"
	UserAccount_SettleSubmissionRefund_FullMethodName   = "/pb.UserAccount/SettleSubmissionRefund"
)

type UserAccountClient interface {
	CheckBalance(ctx context.Context, in *CheckBalanceRequest, opts ...grpc.CallOption) (*CheckBalanceResponse, error)
	GetBalance(ctx context.Context, in *GetBalanceRequest, opts ...grpc.CallOption) (*GetBalanceResponse, error)
	PreDeduct(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error)
	ReturnPreDeduct(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error)
	DeductFrozen(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error)
	FreezeTenantRefundPower(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error)
	ReleaseTenantRefundPower(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error)
	SettleSubmissionRefund(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error)
}

type userAccountClient struct {
	cc grpc.ClientConnInterface
}

func NewUserAccountClient(cc grpc.ClientConnInterface) UserAccountClient {
	return &userAccountClient{cc}
}

func (c *userAccountClient) CheckBalance(ctx context.Context, in *CheckBalanceRequest, opts ...grpc.CallOption) (*CheckBalanceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CheckBalanceResponse)
	err := c.cc.Invoke(ctx, UserAccount_CheckBalance_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) GetBalance(ctx context.Context, in *GetBalanceRequest, opts ...grpc.CallOption) (*GetBalanceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetBalanceResponse)
	err := c.cc.Invoke(ctx, UserAccount_GetBalance_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) PreDeduct(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PreDeductResponse)
	err := c.cc.Invoke(ctx, UserAccount_PreDeduct_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) ReturnPreDeduct(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PreDeductResponse)
	err := c.cc.Invoke(ctx, UserAccount_ReturnPreDeduct_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) DeductFrozen(ctx context.Context, in *PreDeductRequest, opts ...grpc.CallOption) (*PreDeductResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PreDeductResponse)
	err := c.cc.Invoke(ctx, UserAccount_DeductFrozen_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) FreezeTenantRefundPower(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SubmissionRefundPowerResponse)
	err := c.cc.Invoke(ctx, UserAccount_FreezeTenantRefundPower_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) ReleaseTenantRefundPower(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SubmissionRefundPowerResponse)
	err := c.cc.Invoke(ctx, UserAccount_ReleaseTenantRefundPower_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userAccountClient) SettleSubmissionRefund(ctx context.Context, in *SubmissionRefundPowerRequest, opts ...grpc.CallOption) (*SubmissionRefundPowerResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SubmissionRefundPowerResponse)
	err := c.cc.Invoke(ctx, UserAccount_SettleSubmissionRefund_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type UserAccountServer interface {
	CheckBalance(context.Context, *CheckBalanceRequest) (*CheckBalanceResponse, error)
	GetBalance(context.Context, *GetBalanceRequest) (*GetBalanceResponse, error)
	PreDeduct(context.Context, *PreDeductRequest) (*PreDeductResponse, error)
	ReturnPreDeduct(context.Context, *PreDeductRequest) (*PreDeductResponse, error)
	DeductFrozen(context.Context, *PreDeductRequest) (*PreDeductResponse, error)
	FreezeTenantRefundPower(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error)
	ReleaseTenantRefundPower(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error)
	SettleSubmissionRefund(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error)
	mustEmbedUnimplementedUserAccountServer()
}

type UnimplementedUserAccountServer struct{}

func (UnimplementedUserAccountServer) CheckBalance(context.Context, *CheckBalanceRequest) (*CheckBalanceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CheckBalance not implemented")
}
func (UnimplementedUserAccountServer) GetBalance(context.Context, *GetBalanceRequest) (*GetBalanceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetBalance not implemented")
}
func (UnimplementedUserAccountServer) PreDeduct(context.Context, *PreDeductRequest) (*PreDeductResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method PreDeduct not implemented")
}
func (UnimplementedUserAccountServer) ReturnPreDeduct(context.Context, *PreDeductRequest) (*PreDeductResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReturnPreDeduct not implemented")
}
func (UnimplementedUserAccountServer) DeductFrozen(context.Context, *PreDeductRequest) (*PreDeductResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeductFrozen not implemented")
}
func (UnimplementedUserAccountServer) FreezeTenantRefundPower(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method FreezeTenantRefundPower not implemented")
}
func (UnimplementedUserAccountServer) ReleaseTenantRefundPower(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReleaseTenantRefundPower not implemented")
}
func (UnimplementedUserAccountServer) SettleSubmissionRefund(context.Context, *SubmissionRefundPowerRequest) (*SubmissionRefundPowerResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SettleSubmissionRefund not implemented")
}
func (UnimplementedUserAccountServer) mustEmbedUnimplementedUserAccountServer() {}
func (UnimplementedUserAccountServer) testEmbeddedByValue()                     {}

type UnsafeUserAccountServer interface {
	mustEmbedUnimplementedUserAccountServer()
}

func RegisterUserAccountServer(s grpc.ServiceRegistrar, srv UserAccountServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&UserAccount_ServiceDesc, srv)
}

func _UserAccount_CheckBalance_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CheckBalanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).CheckBalance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_CheckBalance_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).CheckBalance(ctx, req.(*CheckBalanceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_GetBalance_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetBalanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).GetBalance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_GetBalance_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).GetBalance(ctx, req.(*GetBalanceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_PreDeduct_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PreDeductRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).PreDeduct(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_PreDeduct_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).PreDeduct(ctx, req.(*PreDeductRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_ReturnPreDeduct_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PreDeductRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).ReturnPreDeduct(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_ReturnPreDeduct_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).ReturnPreDeduct(ctx, req.(*PreDeductRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_DeductFrozen_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PreDeductRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).DeductFrozen(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_DeductFrozen_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).DeductFrozen(ctx, req.(*PreDeductRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_FreezeTenantRefundPower_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmissionRefundPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).FreezeTenantRefundPower(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_FreezeTenantRefundPower_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).FreezeTenantRefundPower(ctx, req.(*SubmissionRefundPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_ReleaseTenantRefundPower_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmissionRefundPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).ReleaseTenantRefundPower(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_ReleaseTenantRefundPower_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).ReleaseTenantRefundPower(ctx, req.(*SubmissionRefundPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserAccount_SettleSubmissionRefund_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmissionRefundPowerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserAccountServer).SettleSubmissionRefund(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserAccount_SettleSubmissionRefund_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserAccountServer).SettleSubmissionRefund(ctx, req.(*SubmissionRefundPowerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var UserAccount_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.UserAccount",
	HandlerType: (*UserAccountServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CheckBalance",
			Handler:    _UserAccount_CheckBalance_Handler,
		},
		{
			MethodName: "GetBalance",
			Handler:    _UserAccount_GetBalance_Handler,
		},
		{
			MethodName: "PreDeduct",
			Handler:    _UserAccount_PreDeduct_Handler,
		},
		{
			MethodName: "ReturnPreDeduct",
			Handler:    _UserAccount_ReturnPreDeduct_Handler,
		},
		{
			MethodName: "DeductFrozen",
			Handler:    _UserAccount_DeductFrozen_Handler,
		},
		{
			MethodName: "FreezeTenantRefundPower",
			Handler:    _UserAccount_FreezeTenantRefundPower_Handler,
		},
		{
			MethodName: "ReleaseTenantRefundPower",
			Handler:    _UserAccount_ReleaseTenantRefundPower_Handler,
		},
		{
			MethodName: "SettleSubmissionRefund",
			Handler:    _UserAccount_SettleSubmissionRefund_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "user_account.proto",
}
