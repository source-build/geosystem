package userpb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion7

type LoginInfoClient interface {
	GetLoginRecord(ctx context.Context, in *LoginRecordRequest, opts ...grpc.CallOption) (*LoginInfoResponse, error)
	GetLoginDevice(ctx context.Context, in *LoginDeviceRequest, opts ...grpc.CallOption) (*LoginInfoResponse, error)
}

type loginInfoClient struct {
	cc grpc.ClientConnInterface
}

func NewLoginInfoClient(cc grpc.ClientConnInterface) LoginInfoClient {
	return &loginInfoClient{cc}
}

func (c *loginInfoClient) GetLoginRecord(ctx context.Context, in *LoginRecordRequest, opts ...grpc.CallOption) (*LoginInfoResponse, error) {
	out := new(LoginInfoResponse)
	err := c.cc.Invoke(ctx, "/pb.LoginInfo/getLoginRecord", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *loginInfoClient) GetLoginDevice(ctx context.Context, in *LoginDeviceRequest, opts ...grpc.CallOption) (*LoginInfoResponse, error) {
	out := new(LoginInfoResponse)
	err := c.cc.Invoke(ctx, "/pb.LoginInfo/getLoginDevice", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type LoginInfoServer interface {
	GetLoginRecord(context.Context, *LoginRecordRequest) (*LoginInfoResponse, error)
	GetLoginDevice(context.Context, *LoginDeviceRequest) (*LoginInfoResponse, error)
	mustEmbedUnimplementedLoginInfoServer()
}

type UnimplementedLoginInfoServer struct {
}

func (UnimplementedLoginInfoServer) GetLoginRecord(context.Context, *LoginRecordRequest) (*LoginInfoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetLoginRecord not implemented")
}
func (UnimplementedLoginInfoServer) GetLoginDevice(context.Context, *LoginDeviceRequest) (*LoginInfoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetLoginDevice not implemented")
}
func (UnimplementedLoginInfoServer) mustEmbedUnimplementedLoginInfoServer() {}

type UnsafeLoginInfoServer interface {
	mustEmbedUnimplementedLoginInfoServer()
}

func RegisterLoginInfoServer(s grpc.ServiceRegistrar, srv LoginInfoServer) {
	s.RegisterService(&LoginInfo_ServiceDesc, srv)
}

func _LoginInfo_GetLoginRecord_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(LoginRecordRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LoginInfoServer).GetLoginRecord(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/pb.LoginInfo/getLoginRecord",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LoginInfoServer).GetLoginRecord(ctx, req.(*LoginRecordRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _LoginInfo_GetLoginDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(LoginDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LoginInfoServer).GetLoginDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/pb.LoginInfo/getLoginDevice",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LoginInfoServer).GetLoginDevice(ctx, req.(*LoginDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var LoginInfo_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.LoginInfo",
	HandlerType: (*LoginInfoServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "getLoginRecord",
			Handler:    _LoginInfo_GetLoginRecord_Handler,
		},
		{
			MethodName: "getLoginDevice",
			Handler:    _LoginInfo_GetLoginDevice_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "login_info.proto",
}
