package authenticationpb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion7

type LoginActionInspectClient interface {
	SmsPwdInspect(ctx context.Context, in *SmsCaptchaInspectRequest, opts ...grpc.CallOption) (*LoginActionInspectResponse, error)
	EmailPwdInspect(ctx context.Context, in *EmailCaptchaInspectRequest, opts ...grpc.CallOption) (*LoginActionInspectResponse, error)
}

type loginActionInspectClient struct {
	cc grpc.ClientConnInterface
}

func NewLoginActionInspectClient(cc grpc.ClientConnInterface) LoginActionInspectClient {
	return &loginActionInspectClient{cc}
}

func (c *loginActionInspectClient) SmsPwdInspect(ctx context.Context, in *SmsCaptchaInspectRequest, opts ...grpc.CallOption) (*LoginActionInspectResponse, error) {
	out := new(LoginActionInspectResponse)
	err := c.cc.Invoke(ctx, "/pb.LoginActionInspect/SmsPwdInspect", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *loginActionInspectClient) EmailPwdInspect(ctx context.Context, in *EmailCaptchaInspectRequest, opts ...grpc.CallOption) (*LoginActionInspectResponse, error) {
	out := new(LoginActionInspectResponse)
	err := c.cc.Invoke(ctx, "/pb.LoginActionInspect/EmailPwdInspect", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type LoginActionInspectServer interface {
	SmsPwdInspect(context.Context, *SmsCaptchaInspectRequest) (*LoginActionInspectResponse, error)
	EmailPwdInspect(context.Context, *EmailCaptchaInspectRequest) (*LoginActionInspectResponse, error)
	mustEmbedUnimplementedLoginActionInspectServer()
}

type UnimplementedLoginActionInspectServer struct {
}

func (UnimplementedLoginActionInspectServer) SmsPwdInspect(context.Context, *SmsCaptchaInspectRequest) (*LoginActionInspectResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SmsPwdInspect not implemented")
}
func (UnimplementedLoginActionInspectServer) EmailPwdInspect(context.Context, *EmailCaptchaInspectRequest) (*LoginActionInspectResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method EmailPwdInspect not implemented")
}
func (UnimplementedLoginActionInspectServer) mustEmbedUnimplementedLoginActionInspectServer() {}

type UnsafeLoginActionInspectServer interface {
	mustEmbedUnimplementedLoginActionInspectServer()
}

func RegisterLoginActionInspectServer(s grpc.ServiceRegistrar, srv LoginActionInspectServer) {
	s.RegisterService(&LoginActionInspect_ServiceDesc, srv)
}

func _LoginActionInspect_SmsPwdInspect_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SmsCaptchaInspectRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LoginActionInspectServer).SmsPwdInspect(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/pb.LoginActionInspect/SmsPwdInspect",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LoginActionInspectServer).SmsPwdInspect(ctx, req.(*SmsCaptchaInspectRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _LoginActionInspect_EmailPwdInspect_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EmailCaptchaInspectRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LoginActionInspectServer).EmailPwdInspect(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/pb.LoginActionInspect/EmailPwdInspect",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LoginActionInspectServer).EmailPwdInspect(ctx, req.(*EmailCaptchaInspectRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var LoginActionInspect_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.LoginActionInspect",
	HandlerType: (*LoginActionInspectServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SmsPwdInspect",
			Handler:    _LoginActionInspect_SmsPwdInspect_Handler,
		},
		{
			MethodName: "EmailPwdInspect",
			Handler:    _LoginActionInspect_EmailPwdInspect_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "login_action_inspect.proto",
}
