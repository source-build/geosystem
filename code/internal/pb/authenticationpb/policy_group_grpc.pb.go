package authenticationpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	PolicyGroup_RemoveGroupingPolicies_FullMethodName         = "/pb.PolicyGroup/RemoveGroupingPolicies"
	PolicyGroup_GetRoleForUserById_FullMethodName             = "/pb.PolicyGroup/GetRoleForUserById"
	PolicyGroup_AddGroupingPolicies_FullMethodName            = "/pb.PolicyGroup/AddGroupingPolicies"
	PolicyGroup_RemoveGroupingPoliciesForUser_FullMethodName  = "/pb.PolicyGroup/RemoveGroupingPoliciesForUser"
	PolicyGroup_AddRoleInheritance_FullMethodName             = "/pb.PolicyGroup/AddRoleInheritance"
	PolicyGroup_RemoveRoleInheritance_FullMethodName          = "/pb.PolicyGroup/RemoveRoleInheritance"
	PolicyGroup_UpdateRoleGroupingPoliciesName_FullMethodName = "/pb.PolicyGroup/UpdateRoleGroupingPoliciesName"
	PolicyGroup_RemoveRole_FullMethodName                     = "/pb.PolicyGroup/RemoveRole"
	PolicyGroup_GetPermissionsForUser_FullMethodName          = "/pb.PolicyGroup/GetPermissionsForUser"
	PolicyGroup_AddPolicies_FullMethodName                    = "/pb.PolicyGroup/AddPolicies"
	PolicyGroup_RemovePolicies_FullMethodName                 = "/pb.PolicyGroup/RemovePolicies"
	PolicyGroup_RemovePoliciesByResources_FullMethodName      = "/pb.PolicyGroup/RemovePoliciesByResources"
	PolicyGroup_GetAllGroupingPolicies_FullMethodName         = "/pb.PolicyGroup/GetAllGroupingPolicies"
)

type PolicyGroupClient interface {
	RemoveGroupingPolicies(ctx context.Context, in *PolicyGroupStringRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error)
	GetRoleForUserById(ctx context.Context, in *GetRoleForUserByIdRequest, opts ...grpc.CallOption) (*GetRoleForUserByIdResponse, error)
	AddGroupingPolicies(ctx context.Context, in *AddGroupingPoliciesRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error)
	RemoveGroupingPoliciesForUser(ctx context.Context, in *RemoveGroupingPoliciesForUserRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error)
	AddRoleInheritance(ctx context.Context, in *AddRoleInheritanceRequest, opts ...grpc.CallOption) (*AddRoleInheritanceResponse, error)
	RemoveRoleInheritance(ctx context.Context, in *RemoveRoleInheritanceRequest, opts ...grpc.CallOption) (*RemoveRoleInheritanceResponse, error)
	UpdateRoleGroupingPoliciesName(ctx context.Context, in *UpdateRoleGroupingPoliciesNameRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error)
	RemoveRole(ctx context.Context, in *RemoveRoleRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error)
	GetPermissionsForUser(ctx context.Context, in *GetPermissionsForUserRequest, opts ...grpc.CallOption) (*GetPermissionsForUserResponse, error)
	AddPolicies(ctx context.Context, in *AddPoliciesRequest, opts ...grpc.CallOption) (*AddPoliciesResponse, error)
	RemovePolicies(ctx context.Context, in *RemovePoliciesRequest, opts ...grpc.CallOption) (*RemovePoliciesResponse, error)
	RemovePoliciesByResources(ctx context.Context, in *RemovePoliciesByResourcesRequest, opts ...grpc.CallOption) (*RemovePoliciesByResourcesResponse, error)
	GetAllGroupingPolicies(ctx context.Context, in *GetAllGroupingPoliciesRequest, opts ...grpc.CallOption) (*GetAllGroupingPoliciesResponse, error)
}

type policyGroupClient struct {
	cc grpc.ClientConnInterface
}

func NewPolicyGroupClient(cc grpc.ClientConnInterface) PolicyGroupClient {
	return &policyGroupClient{cc}
}

func (c *policyGroupClient) RemoveGroupingPolicies(ctx context.Context, in *PolicyGroupStringRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonPolicyGroupResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemoveGroupingPolicies_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) GetRoleForUserById(ctx context.Context, in *GetRoleForUserByIdRequest, opts ...grpc.CallOption) (*GetRoleForUserByIdResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetRoleForUserByIdResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_GetRoleForUserById_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) AddGroupingPolicies(ctx context.Context, in *AddGroupingPoliciesRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonPolicyGroupResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_AddGroupingPolicies_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) RemoveGroupingPoliciesForUser(ctx context.Context, in *RemoveGroupingPoliciesForUserRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonPolicyGroupResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemoveGroupingPoliciesForUser_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) AddRoleInheritance(ctx context.Context, in *AddRoleInheritanceRequest, opts ...grpc.CallOption) (*AddRoleInheritanceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(AddRoleInheritanceResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_AddRoleInheritance_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) RemoveRoleInheritance(ctx context.Context, in *RemoveRoleInheritanceRequest, opts ...grpc.CallOption) (*RemoveRoleInheritanceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RemoveRoleInheritanceResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemoveRoleInheritance_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) UpdateRoleGroupingPoliciesName(ctx context.Context, in *UpdateRoleGroupingPoliciesNameRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonPolicyGroupResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_UpdateRoleGroupingPoliciesName_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) RemoveRole(ctx context.Context, in *RemoveRoleRequest, opts ...grpc.CallOption) (*CommonPolicyGroupResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CommonPolicyGroupResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemoveRole_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) GetPermissionsForUser(ctx context.Context, in *GetPermissionsForUserRequest, opts ...grpc.CallOption) (*GetPermissionsForUserResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetPermissionsForUserResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_GetPermissionsForUser_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) AddPolicies(ctx context.Context, in *AddPoliciesRequest, opts ...grpc.CallOption) (*AddPoliciesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(AddPoliciesResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_AddPolicies_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) RemovePolicies(ctx context.Context, in *RemovePoliciesRequest, opts ...grpc.CallOption) (*RemovePoliciesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RemovePoliciesResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemovePolicies_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) RemovePoliciesByResources(ctx context.Context, in *RemovePoliciesByResourcesRequest, opts ...grpc.CallOption) (*RemovePoliciesByResourcesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RemovePoliciesByResourcesResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_RemovePoliciesByResources_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *policyGroupClient) GetAllGroupingPolicies(ctx context.Context, in *GetAllGroupingPoliciesRequest, opts ...grpc.CallOption) (*GetAllGroupingPoliciesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetAllGroupingPoliciesResponse)
	err := c.cc.Invoke(ctx, PolicyGroup_GetAllGroupingPolicies_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type PolicyGroupServer interface {
	RemoveGroupingPolicies(context.Context, *PolicyGroupStringRequest) (*CommonPolicyGroupResponse, error)
	GetRoleForUserById(context.Context, *GetRoleForUserByIdRequest) (*GetRoleForUserByIdResponse, error)
	AddGroupingPolicies(context.Context, *AddGroupingPoliciesRequest) (*CommonPolicyGroupResponse, error)
	RemoveGroupingPoliciesForUser(context.Context, *RemoveGroupingPoliciesForUserRequest) (*CommonPolicyGroupResponse, error)
	AddRoleInheritance(context.Context, *AddRoleInheritanceRequest) (*AddRoleInheritanceResponse, error)
	RemoveRoleInheritance(context.Context, *RemoveRoleInheritanceRequest) (*RemoveRoleInheritanceResponse, error)
	UpdateRoleGroupingPoliciesName(context.Context, *UpdateRoleGroupingPoliciesNameRequest) (*CommonPolicyGroupResponse, error)
	RemoveRole(context.Context, *RemoveRoleRequest) (*CommonPolicyGroupResponse, error)
	GetPermissionsForUser(context.Context, *GetPermissionsForUserRequest) (*GetPermissionsForUserResponse, error)
	AddPolicies(context.Context, *AddPoliciesRequest) (*AddPoliciesResponse, error)
	RemovePolicies(context.Context, *RemovePoliciesRequest) (*RemovePoliciesResponse, error)
	RemovePoliciesByResources(context.Context, *RemovePoliciesByResourcesRequest) (*RemovePoliciesByResourcesResponse, error)
	GetAllGroupingPolicies(context.Context, *GetAllGroupingPoliciesRequest) (*GetAllGroupingPoliciesResponse, error)
	mustEmbedUnimplementedPolicyGroupServer()
}

type UnimplementedPolicyGroupServer struct{}

func (UnimplementedPolicyGroupServer) RemoveGroupingPolicies(context.Context, *PolicyGroupStringRequest) (*CommonPolicyGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemoveGroupingPolicies not implemented")
}
func (UnimplementedPolicyGroupServer) GetRoleForUserById(context.Context, *GetRoleForUserByIdRequest) (*GetRoleForUserByIdResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetRoleForUserById not implemented")
}
func (UnimplementedPolicyGroupServer) AddGroupingPolicies(context.Context, *AddGroupingPoliciesRequest) (*CommonPolicyGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddGroupingPolicies not implemented")
}
func (UnimplementedPolicyGroupServer) RemoveGroupingPoliciesForUser(context.Context, *RemoveGroupingPoliciesForUserRequest) (*CommonPolicyGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemoveGroupingPoliciesForUser not implemented")
}
func (UnimplementedPolicyGroupServer) AddRoleInheritance(context.Context, *AddRoleInheritanceRequest) (*AddRoleInheritanceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddRoleInheritance not implemented")
}
func (UnimplementedPolicyGroupServer) RemoveRoleInheritance(context.Context, *RemoveRoleInheritanceRequest) (*RemoveRoleInheritanceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemoveRoleInheritance not implemented")
}
func (UnimplementedPolicyGroupServer) UpdateRoleGroupingPoliciesName(context.Context, *UpdateRoleGroupingPoliciesNameRequest) (*CommonPolicyGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateRoleGroupingPoliciesName not implemented")
}
func (UnimplementedPolicyGroupServer) RemoveRole(context.Context, *RemoveRoleRequest) (*CommonPolicyGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemoveRole not implemented")
}
func (UnimplementedPolicyGroupServer) GetPermissionsForUser(context.Context, *GetPermissionsForUserRequest) (*GetPermissionsForUserResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPermissionsForUser not implemented")
}
func (UnimplementedPolicyGroupServer) AddPolicies(context.Context, *AddPoliciesRequest) (*AddPoliciesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddPolicies not implemented")
}
func (UnimplementedPolicyGroupServer) RemovePolicies(context.Context, *RemovePoliciesRequest) (*RemovePoliciesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemovePolicies not implemented")
}
func (UnimplementedPolicyGroupServer) RemovePoliciesByResources(context.Context, *RemovePoliciesByResourcesRequest) (*RemovePoliciesByResourcesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemovePoliciesByResources not implemented")
}
func (UnimplementedPolicyGroupServer) GetAllGroupingPolicies(context.Context, *GetAllGroupingPoliciesRequest) (*GetAllGroupingPoliciesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetAllGroupingPolicies not implemented")
}
func (UnimplementedPolicyGroupServer) mustEmbedUnimplementedPolicyGroupServer() {}
func (UnimplementedPolicyGroupServer) testEmbeddedByValue()                     {}

type UnsafePolicyGroupServer interface {
	mustEmbedUnimplementedPolicyGroupServer()
}

func RegisterPolicyGroupServer(s grpc.ServiceRegistrar, srv PolicyGroupServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&PolicyGroup_ServiceDesc, srv)
}

func _PolicyGroup_RemoveGroupingPolicies_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PolicyGroupStringRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemoveGroupingPolicies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemoveGroupingPolicies_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemoveGroupingPolicies(ctx, req.(*PolicyGroupStringRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_GetRoleForUserById_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetRoleForUserByIdRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).GetRoleForUserById(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_GetRoleForUserById_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).GetRoleForUserById(ctx, req.(*GetRoleForUserByIdRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_AddGroupingPolicies_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddGroupingPoliciesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).AddGroupingPolicies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_AddGroupingPolicies_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).AddGroupingPolicies(ctx, req.(*AddGroupingPoliciesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_RemoveGroupingPoliciesForUser_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemoveGroupingPoliciesForUserRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemoveGroupingPoliciesForUser(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemoveGroupingPoliciesForUser_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemoveGroupingPoliciesForUser(ctx, req.(*RemoveGroupingPoliciesForUserRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_AddRoleInheritance_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddRoleInheritanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).AddRoleInheritance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_AddRoleInheritance_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).AddRoleInheritance(ctx, req.(*AddRoleInheritanceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_RemoveRoleInheritance_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemoveRoleInheritanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemoveRoleInheritance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemoveRoleInheritance_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemoveRoleInheritance(ctx, req.(*RemoveRoleInheritanceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_UpdateRoleGroupingPoliciesName_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateRoleGroupingPoliciesNameRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).UpdateRoleGroupingPoliciesName(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_UpdateRoleGroupingPoliciesName_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).UpdateRoleGroupingPoliciesName(ctx, req.(*UpdateRoleGroupingPoliciesNameRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_RemoveRole_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemoveRoleRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemoveRole(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemoveRole_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemoveRole(ctx, req.(*RemoveRoleRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_GetPermissionsForUser_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetPermissionsForUserRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).GetPermissionsForUser(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_GetPermissionsForUser_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).GetPermissionsForUser(ctx, req.(*GetPermissionsForUserRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_AddPolicies_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddPoliciesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).AddPolicies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_AddPolicies_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).AddPolicies(ctx, req.(*AddPoliciesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_RemovePolicies_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemovePoliciesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemovePolicies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemovePolicies_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemovePolicies(ctx, req.(*RemovePoliciesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_RemovePoliciesByResources_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemovePoliciesByResourcesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).RemovePoliciesByResources(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_RemovePoliciesByResources_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).RemovePoliciesByResources(ctx, req.(*RemovePoliciesByResourcesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PolicyGroup_GetAllGroupingPolicies_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetAllGroupingPoliciesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PolicyGroupServer).GetAllGroupingPolicies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: PolicyGroup_GetAllGroupingPolicies_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PolicyGroupServer).GetAllGroupingPolicies(ctx, req.(*GetAllGroupingPoliciesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var PolicyGroup_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.PolicyGroup",
	HandlerType: (*PolicyGroupServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "RemoveGroupingPolicies",
			Handler:    _PolicyGroup_RemoveGroupingPolicies_Handler,
		},
		{
			MethodName: "GetRoleForUserById",
			Handler:    _PolicyGroup_GetRoleForUserById_Handler,
		},
		{
			MethodName: "AddGroupingPolicies",
			Handler:    _PolicyGroup_AddGroupingPolicies_Handler,
		},
		{
			MethodName: "RemoveGroupingPoliciesForUser",
			Handler:    _PolicyGroup_RemoveGroupingPoliciesForUser_Handler,
		},
		{
			MethodName: "AddRoleInheritance",
			Handler:    _PolicyGroup_AddRoleInheritance_Handler,
		},
		{
			MethodName: "RemoveRoleInheritance",
			Handler:    _PolicyGroup_RemoveRoleInheritance_Handler,
		},
		{
			MethodName: "UpdateRoleGroupingPoliciesName",
			Handler:    _PolicyGroup_UpdateRoleGroupingPoliciesName_Handler,
		},
		{
			MethodName: "RemoveRole",
			Handler:    _PolicyGroup_RemoveRole_Handler,
		},
		{
			MethodName: "GetPermissionsForUser",
			Handler:    _PolicyGroup_GetPermissionsForUser_Handler,
		},
		{
			MethodName: "AddPolicies",
			Handler:    _PolicyGroup_AddPolicies_Handler,
		},
		{
			MethodName: "RemovePolicies",
			Handler:    _PolicyGroup_RemovePolicies_Handler,
		},
		{
			MethodName: "RemovePoliciesByResources",
			Handler:    _PolicyGroup_RemovePoliciesByResources_Handler,
		},
		{
			MethodName: "GetAllGroupingPolicies",
			Handler:    _PolicyGroup_GetAllGroupingPolicies_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "policy_group.proto",
}
