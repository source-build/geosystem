package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	UserInfo_GetUserInfo_FullMethodName               = "/pb.UserInfo/GetUserInfo"
	UserInfo_BatchGetUserInfo_FullMethodName          = "/pb.UserInfo/BatchGetUserInfo"
	UserInfo_GetUserPlatformId_FullMethodName         = "/pb.UserInfo/GetUserPlatformId"
	UserInfo_IsIdentification_FullMethodName          = "/pb.UserInfo/IsIdentification"
	UserInfo_GetWechatJsOpenid_FullMethodName         = "/pb.UserInfo/GetWechatJsOpenid"
	UserInfo_GetUserWechatMpOpenid_FullMethodName     = "/pb.UserInfo/GetUserWechatMpOpenid"
	UserInfo_GetUserAlipayMpOpenid_FullMethodName     = "/pb.UserInfo/GetUserAlipayMpOpenid"
	UserInfo_GetMerchantWechatMpOpenid_FullMethodName = "/pb.UserInfo/GetMerchantWechatMpOpenid"
	UserInfo_GetUserPhone_FullMethodName              = "/pb.UserInfo/GetUserPhone"
	UserInfo_IsRoleUsed_FullMethodName                = "/pb.UserInfo/IsRoleUsed"
	UserInfo_SyncUserRoles_FullMethodName             = "/pb.UserInfo/SyncUserRoles"
)

type UserInfoClient interface {
	GetUserInfo(ctx context.Context, in *GetUserInfoRequest, opts ...grpc.CallOption) (*UserInfoByteResponse, error)
	BatchGetUserInfo(ctx context.Context, in *BatchGetUserInfoRequest, opts ...grpc.CallOption) (*UserInfoByteResponse, error)
	GetUserPlatformId(ctx context.Context, in *GetUserPlatformIdRequest, opts ...grpc.CallOption) (*GetUserPlatformIdResponse, error)
	IsIdentification(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*UserInfoSuccessResponse, error)
	GetWechatJsOpenid(ctx context.Context, in *GetWechatJsOpenidRequest, opts ...grpc.CallOption) (*GetUserWechatJsOpenidResponse, error)
	GetUserWechatMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserWechatJsOpenidResponse, error)
	GetUserAlipayMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserAlipayMpOpenidResponse, error)
	GetMerchantWechatMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetMerchantWechatMPOpenidResponse, error)
	GetUserPhone(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserPhoneResponse, error)
	IsRoleUsed(ctx context.Context, in *IsRoleUsedRequest, opts ...grpc.CallOption) (*IsRoleUsedResponse, error)
	SyncUserRoles(ctx context.Context, in *SyncUserRolesRequest, opts ...grpc.CallOption) (*SyncUserRolesResponse, error)
}

type userInfoClient struct {
	cc grpc.ClientConnInterface
}

func NewUserInfoClient(cc grpc.ClientConnInterface) UserInfoClient {
	return &userInfoClient{cc}
}

func (c *userInfoClient) GetUserInfo(ctx context.Context, in *GetUserInfoRequest, opts ...grpc.CallOption) (*UserInfoByteResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UserInfoByteResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetUserInfo_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) BatchGetUserInfo(ctx context.Context, in *BatchGetUserInfoRequest, opts ...grpc.CallOption) (*UserInfoByteResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UserInfoByteResponse)
	err := c.cc.Invoke(ctx, UserInfo_BatchGetUserInfo_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetUserPlatformId(ctx context.Context, in *GetUserPlatformIdRequest, opts ...grpc.CallOption) (*GetUserPlatformIdResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserPlatformIdResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetUserPlatformId_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) IsIdentification(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*UserInfoSuccessResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UserInfoSuccessResponse)
	err := c.cc.Invoke(ctx, UserInfo_IsIdentification_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetWechatJsOpenid(ctx context.Context, in *GetWechatJsOpenidRequest, opts ...grpc.CallOption) (*GetUserWechatJsOpenidResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserWechatJsOpenidResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetWechatJsOpenid_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetUserWechatMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserWechatJsOpenidResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserWechatJsOpenidResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetUserWechatMpOpenid_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetUserAlipayMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserAlipayMpOpenidResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserAlipayMpOpenidResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetUserAlipayMpOpenid_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetMerchantWechatMpOpenid(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetMerchantWechatMPOpenidResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetMerchantWechatMPOpenidResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetMerchantWechatMpOpenid_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) GetUserPhone(ctx context.Context, in *UserInfoIdRequest, opts ...grpc.CallOption) (*GetUserPhoneResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserPhoneResponse)
	err := c.cc.Invoke(ctx, UserInfo_GetUserPhone_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) IsRoleUsed(ctx context.Context, in *IsRoleUsedRequest, opts ...grpc.CallOption) (*IsRoleUsedResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(IsRoleUsedResponse)
	err := c.cc.Invoke(ctx, UserInfo_IsRoleUsed_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *userInfoClient) SyncUserRoles(ctx context.Context, in *SyncUserRolesRequest, opts ...grpc.CallOption) (*SyncUserRolesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SyncUserRolesResponse)
	err := c.cc.Invoke(ctx, UserInfo_SyncUserRoles_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type UserInfoServer interface {
	GetUserInfo(context.Context, *GetUserInfoRequest) (*UserInfoByteResponse, error)
	BatchGetUserInfo(context.Context, *BatchGetUserInfoRequest) (*UserInfoByteResponse, error)
	GetUserPlatformId(context.Context, *GetUserPlatformIdRequest) (*GetUserPlatformIdResponse, error)
	IsIdentification(context.Context, *UserInfoIdRequest) (*UserInfoSuccessResponse, error)
	GetWechatJsOpenid(context.Context, *GetWechatJsOpenidRequest) (*GetUserWechatJsOpenidResponse, error)
	GetUserWechatMpOpenid(context.Context, *UserInfoIdRequest) (*GetUserWechatJsOpenidResponse, error)
	GetUserAlipayMpOpenid(context.Context, *UserInfoIdRequest) (*GetUserAlipayMpOpenidResponse, error)
	GetMerchantWechatMpOpenid(context.Context, *UserInfoIdRequest) (*GetMerchantWechatMPOpenidResponse, error)
	GetUserPhone(context.Context, *UserInfoIdRequest) (*GetUserPhoneResponse, error)
	IsRoleUsed(context.Context, *IsRoleUsedRequest) (*IsRoleUsedResponse, error)
	SyncUserRoles(context.Context, *SyncUserRolesRequest) (*SyncUserRolesResponse, error)
	mustEmbedUnimplementedUserInfoServer()
}

type UnimplementedUserInfoServer struct{}

func (UnimplementedUserInfoServer) GetUserInfo(context.Context, *GetUserInfoRequest) (*UserInfoByteResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserInfo not implemented")
}
func (UnimplementedUserInfoServer) BatchGetUserInfo(context.Context, *BatchGetUserInfoRequest) (*UserInfoByteResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method BatchGetUserInfo not implemented")
}
func (UnimplementedUserInfoServer) GetUserPlatformId(context.Context, *GetUserPlatformIdRequest) (*GetUserPlatformIdResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserPlatformId not implemented")
}
func (UnimplementedUserInfoServer) IsIdentification(context.Context, *UserInfoIdRequest) (*UserInfoSuccessResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method IsIdentification not implemented")
}
func (UnimplementedUserInfoServer) GetWechatJsOpenid(context.Context, *GetWechatJsOpenidRequest) (*GetUserWechatJsOpenidResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetWechatJsOpenid not implemented")
}
func (UnimplementedUserInfoServer) GetUserWechatMpOpenid(context.Context, *UserInfoIdRequest) (*GetUserWechatJsOpenidResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserWechatMpOpenid not implemented")
}
func (UnimplementedUserInfoServer) GetUserAlipayMpOpenid(context.Context, *UserInfoIdRequest) (*GetUserAlipayMpOpenidResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserAlipayMpOpenid not implemented")
}
func (UnimplementedUserInfoServer) GetMerchantWechatMpOpenid(context.Context, *UserInfoIdRequest) (*GetMerchantWechatMPOpenidResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetMerchantWechatMpOpenid not implemented")
}
func (UnimplementedUserInfoServer) GetUserPhone(context.Context, *UserInfoIdRequest) (*GetUserPhoneResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserPhone not implemented")
}
func (UnimplementedUserInfoServer) IsRoleUsed(context.Context, *IsRoleUsedRequest) (*IsRoleUsedResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method IsRoleUsed not implemented")
}
func (UnimplementedUserInfoServer) SyncUserRoles(context.Context, *SyncUserRolesRequest) (*SyncUserRolesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SyncUserRoles not implemented")
}
func (UnimplementedUserInfoServer) mustEmbedUnimplementedUserInfoServer() {}
func (UnimplementedUserInfoServer) testEmbeddedByValue()                  {}

type UnsafeUserInfoServer interface {
	mustEmbedUnimplementedUserInfoServer()
}

func RegisterUserInfoServer(s grpc.ServiceRegistrar, srv UserInfoServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&UserInfo_ServiceDesc, srv)
}

func _UserInfo_GetUserInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetUserInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetUserInfo_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetUserInfo(ctx, req.(*GetUserInfoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_BatchGetUserInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(BatchGetUserInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).BatchGetUserInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_BatchGetUserInfo_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).BatchGetUserInfo(ctx, req.(*BatchGetUserInfoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetUserPlatformId_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserPlatformIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetUserPlatformId(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetUserPlatformId_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetUserPlatformId(ctx, req.(*GetUserPlatformIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_IsIdentification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UserInfoIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).IsIdentification(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_IsIdentification_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).IsIdentification(ctx, req.(*UserInfoIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetWechatJsOpenid_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetWechatJsOpenidRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetWechatJsOpenid(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetWechatJsOpenid_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetWechatJsOpenid(ctx, req.(*GetWechatJsOpenidRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetUserWechatMpOpenid_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UserInfoIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetUserWechatMpOpenid(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetUserWechatMpOpenid_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetUserWechatMpOpenid(ctx, req.(*UserInfoIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetUserAlipayMpOpenid_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UserInfoIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetUserAlipayMpOpenid(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetUserAlipayMpOpenid_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetUserAlipayMpOpenid(ctx, req.(*UserInfoIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetMerchantWechatMpOpenid_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UserInfoIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetMerchantWechatMpOpenid(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetMerchantWechatMpOpenid_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetMerchantWechatMpOpenid(ctx, req.(*UserInfoIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_GetUserPhone_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UserInfoIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).GetUserPhone(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_GetUserPhone_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).GetUserPhone(ctx, req.(*UserInfoIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_IsRoleUsed_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(IsRoleUsedRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).IsRoleUsed(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_IsRoleUsed_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).IsRoleUsed(ctx, req.(*IsRoleUsedRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _UserInfo_SyncUserRoles_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SyncUserRolesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserInfoServer).SyncUserRoles(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: UserInfo_SyncUserRoles_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserInfoServer).SyncUserRoles(ctx, req.(*SyncUserRolesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var UserInfo_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.UserInfo",
	HandlerType: (*UserInfoServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetUserInfo",
			Handler:    _UserInfo_GetUserInfo_Handler,
		},
		{
			MethodName: "BatchGetUserInfo",
			Handler:    _UserInfo_BatchGetUserInfo_Handler,
		},
		{
			MethodName: "GetUserPlatformId",
			Handler:    _UserInfo_GetUserPlatformId_Handler,
		},
		{
			MethodName: "IsIdentification",
			Handler:    _UserInfo_IsIdentification_Handler,
		},
		{
			MethodName: "GetWechatJsOpenid",
			Handler:    _UserInfo_GetWechatJsOpenid_Handler,
		},
		{
			MethodName: "GetUserWechatMpOpenid",
			Handler:    _UserInfo_GetUserWechatMpOpenid_Handler,
		},
		{
			MethodName: "GetUserAlipayMpOpenid",
			Handler:    _UserInfo_GetUserAlipayMpOpenid_Handler,
		},
		{
			MethodName: "GetMerchantWechatMpOpenid",
			Handler:    _UserInfo_GetMerchantWechatMpOpenid_Handler,
		},
		{
			MethodName: "GetUserPhone",
			Handler:    _UserInfo_GetUserPhone_Handler,
		},
		{
			MethodName: "IsRoleUsed",
			Handler:    _UserInfo_IsRoleUsed_Handler,
		},
		{
			MethodName: "SyncUserRoles",
			Handler:    _UserInfo_SyncUserRoles_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "user_info.proto",
}
