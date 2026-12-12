package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	UserSetting_GetUserSetting_FullMethodName     = "/pb.UserSetting/GetUserSetting"
	UserSetting_GetAllUserSettings_FullMethodName = "/pb.UserSetting/GetAllUserSettings"
)

type UserSettingClient interface {
	GetUserSetting(ctx context.Context, in *GetUserSettingRequest, opts ...grpc.CallOption) (*GetUserSettingResponse, error)
	GetAllUserSettings(ctx context.Context, in *GetAllUserSettingsRequest, opts ...grpc.CallOption) (*GetAllUserSettingsResponse, error)
}

type userSettingClient struct {
	cc grpc.ClientConnInterface
}

func NewUserSettingClient(cc grpc.ClientConnInterface) UserSettingClient {
	return &userSettingClient{cc}
}

func (c *userSettingClient) GetUserSetting(ctx context.Context, in *GetUserSettingRequest, opts ...grpc.CallOption) (*GetUserSettingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserSettingResponse)
	err := c.cc.Invoke(ctx, UserSetting_GetUserSetting_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userSettingClient) GetAllUserSettings(ctx context.Context, in *GetAllUserSettingsRequest, opts ...grpc.CallOption) (*GetAllUserSettingsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetAllUserSettingsResponse)
	err := c.cc.Invoke(ctx, UserSetting_GetAllUserSettings_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type UserSettingServer interface {
	GetUserSetting(context.Context, *GetUserSettingRequest) (*GetUserSettingResponse, error)
	GetAllUserSettings(context.Context, *GetAllUserSettingsRequest) (*GetAllUserSettingsResponse, error)
	mustEmbedUnimplementedUserSettingServer()
}

type UnimplementedUserSettingServer struct{}

func (UnimplementedUserSettingServer) GetUserSetting(context.Context, *GetUserSettingRequest) (*GetUserSettingResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserSetting not implemented")
}
func (UnimplementedUserSettingServer) GetAllUserSettings(context.Context, *GetAllUserSettingsRequest) (*GetAllUserSettingsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetAllUserSettings not implemented")
}
func (UnimplementedUserSettingServer) mustEmbedUnimplementedUserSettingServer() {}
func (UnimplementedUserSettingServer) testEmbeddedByValue()                     {}

type UnsafeUserSettingServer interface {
	mustEmbedUnimplementedUserSettingServer()
}

func RegisterUserSettingServer(s grpc.ServiceRegistrar, srv UserSettingServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&UserSetting_ServiceDesc, srv)
}

func _UserSetting_GetUserSetting_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserSettingRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserSettingServer).GetUserSetting(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserSetting_GetUserSetting_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserSettingServer).GetUserSetting(ctx, req.(*GetUserSettingRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserSetting_GetAllUserSettings_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetAllUserSettingsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserSettingServer).GetAllUserSettings(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserSetting_GetAllUserSettings_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserSettingServer).GetAllUserSettings(ctx, req.(*GetAllUserSettingsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var UserSetting_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.UserSetting",
	HandlerType: (*UserSettingServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetUserSetting",
			Handler:    _UserSetting_GetUserSetting_Handler,
		},
		{
			MethodName: "GetAllUserSettings",
			Handler:    _UserSetting_GetAllUserSettings_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "user_setting.proto",
}
