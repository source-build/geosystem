package authenticationpb

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type GetRoleForUserByIdRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetRoleForUserByIdRequest) Reset() {
	*x = GetRoleForUserByIdRequest{}
	mi := &file_policy_group_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetRoleForUserByIdRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetRoleForUserByIdRequest) ProtoMessage() {}

func (x *GetRoleForUserByIdRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetRoleForUserByIdRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{0}
}

func (x *GetRoleForUserByIdRequest) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

type PolicyGroupStringRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Identifier    string                 `protobuf:"bytes,1,opt,name=identifier,proto3" json:"identifier,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PolicyGroupStringRequest) Reset() {
	*x = PolicyGroupStringRequest{}
	mi := &file_policy_group_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PolicyGroupStringRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PolicyGroupStringRequest) ProtoMessage() {}

func (x *PolicyGroupStringRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PolicyGroupStringRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{1}
}

func (x *PolicyGroupStringRequest) GetIdentifier() string {
	if x != nil {
		return x.Identifier
	}
	return ""
}

type AddGroupingPoliciesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Roles         []byte                 `protobuf:"bytes,2,opt,name=roles,proto3" json:"roles,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddGroupingPoliciesRequest) Reset() {
	*x = AddGroupingPoliciesRequest{}
	mi := &file_policy_group_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddGroupingPoliciesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddGroupingPoliciesRequest) ProtoMessage() {}

func (x *AddGroupingPoliciesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AddGroupingPoliciesRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{2}
}

func (x *AddGroupingPoliciesRequest) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *AddGroupingPoliciesRequest) GetRoles() []byte {
	if x != nil {
		return x.Roles
	}
	return nil
}

type RemoveGroupingPoliciesForUserRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Roles         []byte                 `protobuf:"bytes,2,opt,name=roles,proto3" json:"roles,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemoveGroupingPoliciesForUserRequest) Reset() {
	*x = RemoveGroupingPoliciesForUserRequest{}
	mi := &file_policy_group_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveGroupingPoliciesForUserRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveGroupingPoliciesForUserRequest) ProtoMessage() {}

func (x *RemoveGroupingPoliciesForUserRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveGroupingPoliciesForUserRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{3}
}

func (x *RemoveGroupingPoliciesForUserRequest) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *RemoveGroupingPoliciesForUserRequest) GetRoles() []byte {
	if x != nil {
		return x.Roles
	}
	return nil
}

type AddRoleInheritanceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Rules         []*StringList          `protobuf:"bytes,1,rep,name=rules,proto3" json:"rules,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddRoleInheritanceRequest) Reset() {
	*x = AddRoleInheritanceRequest{}
	mi := &file_policy_group_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddRoleInheritanceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddRoleInheritanceRequest) ProtoMessage() {}

func (x *AddRoleInheritanceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AddRoleInheritanceRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{4}
}

func (x *AddRoleInheritanceRequest) GetRules() []*StringList {
	if x != nil {
		return x.Rules
	}
	return nil
}

type AddRoleInheritanceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddRoleInheritanceResponse) Reset() {
	*x = AddRoleInheritanceResponse{}
	mi := &file_policy_group_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddRoleInheritanceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddRoleInheritanceResponse) ProtoMessage() {}

func (x *AddRoleInheritanceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AddRoleInheritanceResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{5}
}

func (x *AddRoleInheritanceResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type RemoveRoleInheritanceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Rules         []*StringList          `protobuf:"bytes,1,rep,name=rules,proto3" json:"rules,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemoveRoleInheritanceRequest) Reset() {
	*x = RemoveRoleInheritanceRequest{}
	mi := &file_policy_group_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveRoleInheritanceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveRoleInheritanceRequest) ProtoMessage() {}

func (x *RemoveRoleInheritanceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveRoleInheritanceRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{6}
}

func (x *RemoveRoleInheritanceRequest) GetRules() []*StringList {
	if x != nil {
		return x.Rules
	}
	return nil
}

type RemoveRoleInheritanceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemoveRoleInheritanceResponse) Reset() {
	*x = RemoveRoleInheritanceResponse{}
	mi := &file_policy_group_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveRoleInheritanceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveRoleInheritanceResponse) ProtoMessage() {}

func (x *RemoveRoleInheritanceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveRoleInheritanceResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{7}
}

func (x *RemoveRoleInheritanceResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type UpdateRoleGroupingPoliciesNameRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	OldRoleName   string                 `protobuf:"bytes,1,opt,name=old_role_name,json=oldRoleName,proto3" json:"old_role_name,omitempty"`
	NewRoleName   string                 `protobuf:"bytes,2,opt,name=new_role_name,json=newRoleName,proto3" json:"new_role_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UpdateRoleGroupingPoliciesNameRequest) Reset() {
	*x = UpdateRoleGroupingPoliciesNameRequest{}
	mi := &file_policy_group_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdateRoleGroupingPoliciesNameRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdateRoleGroupingPoliciesNameRequest) ProtoMessage() {}

func (x *UpdateRoleGroupingPoliciesNameRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UpdateRoleGroupingPoliciesNameRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{8}
}

func (x *UpdateRoleGroupingPoliciesNameRequest) GetOldRoleName() string {
	if x != nil {
		return x.OldRoleName
	}
	return ""
}

func (x *UpdateRoleGroupingPoliciesNameRequest) GetNewRoleName() string {
	if x != nil {
		return x.NewRoleName
	}
	return ""
}

type RemoveRoleRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RoleName      string                 `protobuf:"bytes,1,opt,name=role_name,json=roleName,proto3" json:"role_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemoveRoleRequest) Reset() {
	*x = RemoveRoleRequest{}
	mi := &file_policy_group_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveRoleRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveRoleRequest) ProtoMessage() {}

func (x *RemoveRoleRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveRoleRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{9}
}

func (x *RemoveRoleRequest) GetRoleName() string {
	if x != nil {
		return x.RoleName
	}
	return ""
}

type GetPermissionsForUserRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RoleName      string                 `protobuf:"bytes,1,opt,name=role_name,json=roleName,proto3" json:"role_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPermissionsForUserRequest) Reset() {
	*x = GetPermissionsForUserRequest{}
	mi := &file_policy_group_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPermissionsForUserRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPermissionsForUserRequest) ProtoMessage() {}

func (x *GetPermissionsForUserRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetPermissionsForUserRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{10}
}

func (x *GetPermissionsForUserRequest) GetRoleName() string {
	if x != nil {
		return x.RoleName
	}
	return ""
}

type StringList struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Items         []string               `protobuf:"bytes,1,rep,name=items,proto3" json:"items,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *StringList) Reset() {
	*x = StringList{}
	mi := &file_policy_group_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *StringList) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*StringList) ProtoMessage() {}

func (x *StringList) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*StringList) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{11}
}

func (x *StringList) GetItems() []string {
	if x != nil {
		return x.Items
	}
	return nil
}

type GetPermissionsForUserResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	Result        []*StringList          `protobuf:"bytes,2,rep,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPermissionsForUserResponse) Reset() {
	*x = GetPermissionsForUserResponse{}
	mi := &file_policy_group_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPermissionsForUserResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPermissionsForUserResponse) ProtoMessage() {}

func (x *GetPermissionsForUserResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetPermissionsForUserResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{12}
}

func (x *GetPermissionsForUserResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *GetPermissionsForUserResponse) GetResult() []*StringList {
	if x != nil {
		return x.Result
	}
	return nil
}

type AddPoliciesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Rules         []*StringList          `protobuf:"bytes,1,rep,name=rules,proto3" json:"rules,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddPoliciesRequest) Reset() {
	*x = AddPoliciesRequest{}
	mi := &file_policy_group_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddPoliciesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddPoliciesRequest) ProtoMessage() {}

func (x *AddPoliciesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AddPoliciesRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{13}
}

func (x *AddPoliciesRequest) GetRules() []*StringList {
	if x != nil {
		return x.Rules
	}
	return nil
}

type AddPoliciesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddPoliciesResponse) Reset() {
	*x = AddPoliciesResponse{}
	mi := &file_policy_group_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddPoliciesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddPoliciesResponse) ProtoMessage() {}

func (x *AddPoliciesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AddPoliciesResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{14}
}

func (x *AddPoliciesResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type RemovePoliciesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Rules         []*StringList          `protobuf:"bytes,1,rep,name=rules,proto3" json:"rules,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemovePoliciesRequest) Reset() {
	*x = RemovePoliciesRequest{}
	mi := &file_policy_group_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemovePoliciesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemovePoliciesRequest) ProtoMessage() {}

func (x *RemovePoliciesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemovePoliciesRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{15}
}

func (x *RemovePoliciesRequest) GetRules() []*StringList {
	if x != nil {
		return x.Rules
	}
	return nil
}

type RemovePoliciesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemovePoliciesResponse) Reset() {
	*x = RemovePoliciesResponse{}
	mi := &file_policy_group_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemovePoliciesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemovePoliciesResponse) ProtoMessage() {}

func (x *RemovePoliciesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemovePoliciesResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{16}
}

func (x *RemovePoliciesResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type RemovePoliciesByResourcesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ResourceNames []string               `protobuf:"bytes,1,rep,name=resource_names,json=resourceNames,proto3" json:"resource_names,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemovePoliciesByResourcesRequest) Reset() {
	*x = RemovePoliciesByResourcesRequest{}
	mi := &file_policy_group_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemovePoliciesByResourcesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemovePoliciesByResourcesRequest) ProtoMessage() {}

func (x *RemovePoliciesByResourcesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemovePoliciesByResourcesRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{17}
}

func (x *RemovePoliciesByResourcesRequest) GetResourceNames() []string {
	if x != nil {
		return x.ResourceNames
	}
	return nil
}

type RemovePoliciesByResourcesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemovePoliciesByResourcesResponse) Reset() {
	*x = RemovePoliciesByResourcesResponse{}
	mi := &file_policy_group_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemovePoliciesByResourcesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemovePoliciesByResourcesResponse) ProtoMessage() {}

func (x *RemovePoliciesByResourcesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemovePoliciesByResourcesResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{18}
}

func (x *RemovePoliciesByResourcesResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type GetRoleForUserByIdResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
	Result        []byte                 `protobuf:"bytes,2,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetRoleForUserByIdResponse) Reset() {
	*x = GetRoleForUserByIdResponse{}
	mi := &file_policy_group_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetRoleForUserByIdResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetRoleForUserByIdResponse) ProtoMessage() {}

func (x *GetRoleForUserByIdResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetRoleForUserByIdResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{19}
}

func (x *GetRoleForUserByIdResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetRoleForUserByIdResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

type CommonPolicyGroupResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
	Result        []byte                 `protobuf:"bytes,2,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CommonPolicyGroupResponse) Reset() {
	*x = CommonPolicyGroupResponse{}
	mi := &file_policy_group_proto_msgTypes[20]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CommonPolicyGroupResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CommonPolicyGroupResponse) ProtoMessage() {}

func (x *CommonPolicyGroupResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[20]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CommonPolicyGroupResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{20}
}

func (x *CommonPolicyGroupResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *CommonPolicyGroupResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

type GetAllGroupingPoliciesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllGroupingPoliciesRequest) Reset() {
	*x = GetAllGroupingPoliciesRequest{}
	mi := &file_policy_group_proto_msgTypes[21]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllGroupingPoliciesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllGroupingPoliciesRequest) ProtoMessage() {}

func (x *GetAllGroupingPoliciesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[21]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllGroupingPoliciesRequest) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{21}
}

type GetAllGroupingPoliciesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	Rules         []*StringList          `protobuf:"bytes,2,rep,name=rules,proto3" json:"rules,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllGroupingPoliciesResponse) Reset() {
	*x = GetAllGroupingPoliciesResponse{}
	mi := &file_policy_group_proto_msgTypes[22]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllGroupingPoliciesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllGroupingPoliciesResponse) ProtoMessage() {}

func (x *GetAllGroupingPoliciesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_policy_group_proto_msgTypes[22]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllGroupingPoliciesResponse) Descriptor() ([]byte, []int) {
	return file_policy_group_proto_rawDescGZIP(), []int{22}
}

func (x *GetAllGroupingPoliciesResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *GetAllGroupingPoliciesResponse) GetRules() []*StringList {
	if x != nil {
		return x.Rules
	}
	return nil
}

var File_policy_group_proto protoreflect.FileDescriptor

const file_policy_group_proto_rawDesc = "" +
	"\n" +
	"\x12policy_group.proto\x12\x02pb\"+\n" +
	"\x19GetRoleForUserByIdRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x04R\x02id\":\n" +
	"\x18PolicyGroupStringRequest\x12\x1e\n" +
	"\n" +
	"identifier\x18\x01 \x01(\tR\n" +
	"identifier\"B\n" +
	"\x1aAddGroupingPoliciesRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x04R\x02id\x12\x14\n" +
	"\x05roles\x18\x02 \x01(\fR\x05roles\"L\n" +
	"$RemoveGroupingPoliciesForUserRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x04R\x02id\x12\x14\n" +
	"\x05roles\x18\x02 \x01(\fR\x05roles\"A\n" +
	"\x19AddRoleInheritanceRequest\x12$\n" +
	"\x05rules\x18\x01 \x03(\v2\x0e.pb.StringListR\x05rules\"6\n" +
	"\x1aAddRoleInheritanceResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\"D\n" +
	"\x1cRemoveRoleInheritanceRequest\x12$\n" +
	"\x05rules\x18\x01 \x03(\v2\x0e.pb.StringListR\x05rules\"9\n" +
	"\x1dRemoveRoleInheritanceResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\"o\n" +
	"%UpdateRoleGroupingPoliciesNameRequest\x12\"\n" +
	"\rold_role_name\x18\x01 \x01(\tR\voldRoleName\x12\"\n" +
	"\rnew_role_name\x18\x02 \x01(\tR\vnewRoleName\"0\n" +
	"\x11RemoveRoleRequest\x12\x1b\n" +
	"\trole_name\x18\x01 \x01(\tR\broleName\";\n" +
	"\x1cGetPermissionsForUserRequest\x12\x1b\n" +
	"\trole_name\x18\x01 \x01(\tR\broleName\"\"\n" +
	"\n" +
	"StringList\x12\x14\n" +
	"\x05items\x18\x01 \x03(\tR\x05items\"a\n" +
	"\x1dGetPermissionsForUserResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\x12&\n" +
	"\x06result\x18\x02 \x03(\v2\x0e.pb.StringListR\x06result\":\n" +
	"\x12AddPoliciesRequest\x12$\n" +
	"\x05rules\x18\x01 \x03(\v2\x0e.pb.StringListR\x05rules\"/\n" +
	"\x13AddPoliciesResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\"=\n" +
	"\x15RemovePoliciesRequest\x12$\n" +
	"\x05rules\x18\x01 \x03(\v2\x0e.pb.StringListR\x05rules\"2\n" +
	"\x16RemovePoliciesResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\"I\n" +
	" RemovePoliciesByResourcesRequest\x12%\n" +
	"\x0eresource_names\x18\x01 \x03(\tR\rresourceNames\"=\n" +
	"!RemovePoliciesByResourcesResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\"H\n" +
	"\x1aGetRoleForUserByIdResponse\x12\x12\n" +
	"\x04code\x18\x01 \x01(\x05R\x04code\x12\x16\n" +
	"\x06result\x18\x02 \x01(\fR\x06result\"G\n" +
	"\x19CommonPolicyGroupResponse\x12\x12\n" +
	"\x04code\x18\x01 \x01(\x05R\x04code\x12\x16\n" +
	"\x06result\x18\x02 \x01(\fR\x06result\"\x1f\n" +
	"\x1dGetAllGroupingPoliciesRequest\"`\n" +
	"\x1eGetAllGroupingPoliciesResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\x12$\n" +
	"\x05rules\x18\x02 \x03(\v2\x0e.pb.StringListR\x05rules2\x8e\t\n" +
	"\vPolicyGroup\x12U\n" +
	"\x16RemoveGroupingPolicies\x12\x1c.pb.PolicyGroupStringRequest\x1a\x1d.pb.CommonPolicyGroupResponse\x12S\n" +
	"\x12GetRoleForUserById\x12\x1d.pb.GetRoleForUserByIdRequest\x1a\x1e.pb.GetRoleForUserByIdResponse\x12T\n" +
	"\x13AddGroupingPolicies\x12\x1e.pb.AddGroupingPoliciesRequest\x1a\x1d.pb.CommonPolicyGroupResponse\x12h\n" +
	"\x1dRemoveGroupingPoliciesForUser\x12(.pb.RemoveGroupingPoliciesForUserRequest\x1a\x1d.pb.CommonPolicyGroupResponse\x12S\n" +
	"\x12AddRoleInheritance\x12\x1d.pb.AddRoleInheritanceRequest\x1a\x1e.pb.AddRoleInheritanceResponse\x12\\\n" +
	"\x15RemoveRoleInheritance\x12 .pb.RemoveRoleInheritanceRequest\x1a!.pb.RemoveRoleInheritanceResponse\x12j\n" +
	"\x1eUpdateRoleGroupingPoliciesName\x12).pb.UpdateRoleGroupingPoliciesNameRequest\x1a\x1d.pb.CommonPolicyGroupResponse\x12B\n" +
	"\n" +
	"RemoveRole\x12\x15.pb.RemoveRoleRequest\x1a\x1d.pb.CommonPolicyGroupResponse\x12\\\n" +
	"\x15GetPermissionsForUser\x12 .pb.GetPermissionsForUserRequest\x1a!.pb.GetPermissionsForUserResponse\x12>\n" +
	"\vAddPolicies\x12\x16.pb.AddPoliciesRequest\x1a\x17.pb.AddPoliciesResponse\x12G\n" +
	"\x0eRemovePolicies\x12\x19.pb.RemovePoliciesRequest\x1a\x1a.pb.RemovePoliciesResponse\x12h\n" +
	"\x19RemovePoliciesByResources\x12$.pb.RemovePoliciesByResourcesRequest\x1a%.pb.RemovePoliciesByResourcesResponse\x12_\n" +
	"\x16GetAllGroupingPolicies\x12!.pb.GetAllGroupingPoliciesRequest\x1a\".pb.GetAllGroupingPoliciesResponseB\x14Z\x12.;authenticationpbb\x06proto3"

var (
	file_policy_group_proto_rawDescOnce sync.Once
	file_policy_group_proto_rawDescData []byte
)

func file_policy_group_proto_rawDescGZIP() []byte {
	file_policy_group_proto_rawDescOnce.Do(func() {
		file_policy_group_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_policy_group_proto_rawDesc), len(file_policy_group_proto_rawDesc)))
	})
	return file_policy_group_proto_rawDescData
}

var file_policy_group_proto_msgTypes = make([]protoimpl.MessageInfo, 23)
var file_policy_group_proto_goTypes = []any{
	(*GetRoleForUserByIdRequest)(nil),
	(*PolicyGroupStringRequest)(nil),
	(*AddGroupingPoliciesRequest)(nil),
	(*RemoveGroupingPoliciesForUserRequest)(nil),
	(*AddRoleInheritanceRequest)(nil),
	(*AddRoleInheritanceResponse)(nil),
	(*RemoveRoleInheritanceRequest)(nil),
	(*RemoveRoleInheritanceResponse)(nil),
	(*UpdateRoleGroupingPoliciesNameRequest)(nil),
	(*RemoveRoleRequest)(nil),
	(*GetPermissionsForUserRequest)(nil),
	(*StringList)(nil),
	(*GetPermissionsForUserResponse)(nil),
	(*AddPoliciesRequest)(nil),
	(*AddPoliciesResponse)(nil),
	(*RemovePoliciesRequest)(nil),
	(*RemovePoliciesResponse)(nil),
	(*RemovePoliciesByResourcesRequest)(nil),
	(*RemovePoliciesByResourcesResponse)(nil),
	(*GetRoleForUserByIdResponse)(nil),
	(*CommonPolicyGroupResponse)(nil),
	(*GetAllGroupingPoliciesRequest)(nil),
	(*GetAllGroupingPoliciesResponse)(nil),
}
var file_policy_group_proto_depIdxs = []int32{
	11,
	11,
	11,
	11,
	11,
	11,
	1,
	0,
	2,
	3,
	4,
	6,
	8,
	9,
	10,
	13,
	15,
	17,
	21,
	20,
	19,
	20,
	20,
	5,
	7,
	20,
	20,
	12,
	14,
	16,
	18,
	22,
	19,
	6,
	6,
	6,
	0,
}

func init() { file_policy_group_proto_init() }
func file_policy_group_proto_init() {
	if File_policy_group_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_policy_group_proto_rawDesc), len(file_policy_group_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   23,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_policy_group_proto_goTypes,
		DependencyIndexes: file_policy_group_proto_depIdxs,
		MessageInfos:      file_policy_group_proto_msgTypes,
	}.Build()
	File_policy_group_proto = out.File
	file_policy_group_proto_goTypes = nil
	file_policy_group_proto_depIdxs = nil
}
