package userpb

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

type UserInfoIdRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=Id,proto3" json:"Id,omitempty"`
	PlatformId    string                 `protobuf:"bytes,2,opt,name=PlatformId,proto3" json:"PlatformId,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserInfoIdRequest) Reset() {
	*x = UserInfoIdRequest{}
	mi := &file_user_info_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserInfoIdRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserInfoIdRequest) ProtoMessage() {}

func (x *UserInfoIdRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UserInfoIdRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{0}
}

func (x *UserInfoIdRequest) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *UserInfoIdRequest) GetPlatformId() string {
	if x != nil {
		return x.PlatformId
	}
	return ""
}

type GetUserInfoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserIdOpt     *UserInfoIdRequest     `protobuf:"bytes,1,opt,name=UserIdOpt,proto3" json:"UserIdOpt,omitempty"`
	Fields        string                 `protobuf:"bytes,2,opt,name=Fields,proto3" json:"Fields,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserInfoRequest) Reset() {
	*x = GetUserInfoRequest{}
	mi := &file_user_info_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserInfoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserInfoRequest) ProtoMessage() {}

func (x *GetUserInfoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserInfoRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{1}
}

func (x *GetUserInfoRequest) GetUserIdOpt() *UserInfoIdRequest {
	if x != nil {
		return x.UserIdOpt
	}
	return nil
}

func (x *GetUserInfoRequest) GetFields() string {
	if x != nil {
		return x.Fields
	}
	return ""
}

type BatchGetUserInfoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Ids           []uint64               `protobuf:"varint,1,rep,packed,name=Ids,proto3" json:"Ids,omitempty"`
	Fields        string                 `protobuf:"bytes,2,opt,name=Fields,proto3" json:"Fields,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *BatchGetUserInfoRequest) Reset() {
	*x = BatchGetUserInfoRequest{}
	mi := &file_user_info_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *BatchGetUserInfoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*BatchGetUserInfoRequest) ProtoMessage() {}

func (x *BatchGetUserInfoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*BatchGetUserInfoRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{2}
}

func (x *BatchGetUserInfoRequest) GetIds() []uint64 {
	if x != nil {
		return x.Ids
	}
	return nil
}

func (x *BatchGetUserInfoRequest) GetFields() string {
	if x != nil {
		return x.Fields
	}
	return ""
}

type GetWechatJsOpenidRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserIdOpt     *UserInfoIdRequest     `protobuf:"bytes,1,opt,name=UserIdOpt,proto3" json:"UserIdOpt,omitempty"`
	UserType      string                 `protobuf:"bytes,2,opt,name=UserType,proto3" json:"UserType,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetWechatJsOpenidRequest) Reset() {
	*x = GetWechatJsOpenidRequest{}
	mi := &file_user_info_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetWechatJsOpenidRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetWechatJsOpenidRequest) ProtoMessage() {}

func (x *GetWechatJsOpenidRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetWechatJsOpenidRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{3}
}

func (x *GetWechatJsOpenidRequest) GetUserIdOpt() *UserInfoIdRequest {
	if x != nil {
		return x.UserIdOpt
	}
	return nil
}

func (x *GetWechatJsOpenidRequest) GetUserType() string {
	if x != nil {
		return x.UserType
	}
	return ""
}

type GetUserPlatformIdRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserPlatformIdRequest) Reset() {
	*x = GetUserPlatformIdRequest{}
	mi := &file_user_info_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserPlatformIdRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserPlatformIdRequest) ProtoMessage() {}

func (x *GetUserPlatformIdRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserPlatformIdRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{4}
}

func (x *GetUserPlatformIdRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

type IsRoleUsedRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RoleName      string                 `protobuf:"bytes,1,opt,name=RoleName,proto3" json:"RoleName,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *IsRoleUsedRequest) Reset() {
	*x = IsRoleUsedRequest{}
	mi := &file_user_info_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *IsRoleUsedRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*IsRoleUsedRequest) ProtoMessage() {}

func (x *IsRoleUsedRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*IsRoleUsedRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{5}
}

func (x *IsRoleUsedRequest) GetRoleName() string {
	if x != nil {
		return x.RoleName
	}
	return ""
}

type IsRoleUsedResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Used          bool                   `protobuf:"varint,1,opt,name=Used,proto3" json:"Used,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *IsRoleUsedResponse) Reset() {
	*x = IsRoleUsedResponse{}
	mi := &file_user_info_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *IsRoleUsedResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*IsRoleUsedResponse) ProtoMessage() {}

func (x *IsRoleUsedResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*IsRoleUsedResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{6}
}

func (x *IsRoleUsedResponse) GetUsed() bool {
	if x != nil {
		return x.Used
	}
	return false
}

type GetUserPlatformIdResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	PlatformId    string                 `protobuf:"bytes,1,opt,name=PlatformId,proto3" json:"PlatformId,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserPlatformIdResponse) Reset() {
	*x = GetUserPlatformIdResponse{}
	mi := &file_user_info_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserPlatformIdResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserPlatformIdResponse) ProtoMessage() {}

func (x *GetUserPlatformIdResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserPlatformIdResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{7}
}

func (x *GetUserPlatformIdResponse) GetPlatformId() string {
	if x != nil {
		return x.PlatformId
	}
	return ""
}

type GetUserWechatJsOpenidResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,2,opt,name=Code,proto3" json:"Code,omitempty"`
	Openid        string                 `protobuf:"bytes,1,opt,name=Openid,proto3" json:"Openid,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserWechatJsOpenidResponse) Reset() {
	*x = GetUserWechatJsOpenidResponse{}
	mi := &file_user_info_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserWechatJsOpenidResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserWechatJsOpenidResponse) ProtoMessage() {}

func (x *GetUserWechatJsOpenidResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserWechatJsOpenidResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{8}
}

func (x *GetUserWechatJsOpenidResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetUserWechatJsOpenidResponse) GetOpenid() string {
	if x != nil {
		return x.Openid
	}
	return ""
}

type GetMerchantWechatMPOpenidResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,2,opt,name=Code,proto3" json:"Code,omitempty"`
	Openid        string                 `protobuf:"bytes,1,opt,name=Openid,proto3" json:"Openid,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMerchantWechatMPOpenidResponse) Reset() {
	*x = GetMerchantWechatMPOpenidResponse{}
	mi := &file_user_info_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMerchantWechatMPOpenidResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMerchantWechatMPOpenidResponse) ProtoMessage() {}

func (x *GetMerchantWechatMPOpenidResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMerchantWechatMPOpenidResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{9}
}

func (x *GetMerchantWechatMPOpenidResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetMerchantWechatMPOpenidResponse) GetOpenid() string {
	if x != nil {
		return x.Openid
	}
	return ""
}

type GetUserAlipayMpOpenidResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,2,opt,name=Code,proto3" json:"Code,omitempty"`
	Openid        string                 `protobuf:"bytes,1,opt,name=Openid,proto3" json:"Openid,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserAlipayMpOpenidResponse) Reset() {
	*x = GetUserAlipayMpOpenidResponse{}
	mi := &file_user_info_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserAlipayMpOpenidResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserAlipayMpOpenidResponse) ProtoMessage() {}

func (x *GetUserAlipayMpOpenidResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserAlipayMpOpenidResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{10}
}

func (x *GetUserAlipayMpOpenidResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetUserAlipayMpOpenidResponse) GetOpenid() string {
	if x != nil {
		return x.Openid
	}
	return ""
}

type GetUserPhoneResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Phone         string                 `protobuf:"bytes,2,opt,name=Phone,proto3" json:"Phone,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserPhoneResponse) Reset() {
	*x = GetUserPhoneResponse{}
	mi := &file_user_info_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserPhoneResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserPhoneResponse) ProtoMessage() {}

func (x *GetUserPhoneResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserPhoneResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{11}
}

func (x *GetUserPhoneResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetUserPhoneResponse) GetPhone() string {
	if x != nil {
		return x.Phone
	}
	return ""
}

type UserInfoSuccessResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=Success,proto3" json:"Success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserInfoSuccessResponse) Reset() {
	*x = UserInfoSuccessResponse{}
	mi := &file_user_info_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserInfoSuccessResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserInfoSuccessResponse) ProtoMessage() {}

func (x *UserInfoSuccessResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UserInfoSuccessResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{12}
}

func (x *UserInfoSuccessResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

type UserInfoByteResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Result        []byte                 `protobuf:"bytes,1,opt,name=Result,proto3" json:"Result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserInfoByteResponse) Reset() {
	*x = UserInfoByteResponse{}
	mi := &file_user_info_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserInfoByteResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserInfoByteResponse) ProtoMessage() {}

func (x *UserInfoByteResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UserInfoByteResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{13}
}

func (x *UserInfoByteResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

type SyncUserRolesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Roles         string                 `protobuf:"bytes,2,opt,name=Roles,proto3" json:"Roles,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SyncUserRolesRequest) Reset() {
	*x = SyncUserRolesRequest{}
	mi := &file_user_info_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SyncUserRolesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SyncUserRolesRequest) ProtoMessage() {}

func (x *SyncUserRolesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SyncUserRolesRequest) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{14}
}

func (x *SyncUserRolesRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *SyncUserRolesRequest) GetRoles() string {
	if x != nil {
		return x.Roles
	}
	return ""
}

type SyncUserRolesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=Success,proto3" json:"Success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SyncUserRolesResponse) Reset() {
	*x = SyncUserRolesResponse{}
	mi := &file_user_info_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SyncUserRolesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SyncUserRolesResponse) ProtoMessage() {}

func (x *SyncUserRolesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_info_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SyncUserRolesResponse) Descriptor() ([]byte, []int) {
	return file_user_info_proto_rawDescGZIP(), []int{15}
}

func (x *SyncUserRolesResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

var File_user_info_proto protoreflect.FileDescriptor

const file_user_info_proto_rawDesc = "" +
	"\n" +
	"\x0fuser_info.proto\x12\x02pb\"C\n" +
	"\x11UserInfoIdRequest\x12\x0e\n" +
	"\x02Id\x18\x01 \x01(\x04R\x02Id\x12\x1e\n" +
	"\n" +
	"PlatformId\x18\x02 \x01(\tR\n" +
	"PlatformId\"a\n" +
	"\x12GetUserInfoRequest\x123\n" +
	"\tUserIdOpt\x18\x01 \x01(\v2\x15.pb.UserInfoIdRequestR\tUserIdOpt\x12\x16\n" +
	"\x06Fields\x18\x02 \x01(\tR\x06Fields\"C\n" +
	"\x17BatchGetUserInfoRequest\x12\x10\n" +
	"\x03Ids\x18\x01 \x03(\x04R\x03Ids\x12\x16\n" +
	"\x06Fields\x18\x02 \x01(\tR\x06Fields\"k\n" +
	"\x18GetWechatJsOpenidRequest\x123\n" +
	"\tUserIdOpt\x18\x01 \x01(\v2\x15.pb.UserInfoIdRequestR\tUserIdOpt\x12\x1a\n" +
	"\bUserType\x18\x02 \x01(\tR\bUserType\"2\n" +
	"\x18GetUserPlatformIdRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\"/\n" +
	"\x11IsRoleUsedRequest\x12\x1a\n" +
	"\bRoleName\x18\x01 \x01(\tR\bRoleName\"(\n" +
	"\x12IsRoleUsedResponse\x12\x12\n" +
	"\x04Used\x18\x01 \x01(\bR\x04Used\";\n" +
	"\x19GetUserPlatformIdResponse\x12\x1e\n" +
	"\n" +
	"PlatformId\x18\x01 \x01(\tR\n" +
	"PlatformId\"K\n" +
	"\x1dGetUserWechatJsOpenidResponse\x12\x12\n" +
	"\x04Code\x18\x02 \x01(\x05R\x04Code\x12\x16\n" +
	"\x06Openid\x18\x01 \x01(\tR\x06Openid\"O\n" +
	"!GetMerchantWechatMPOpenidResponse\x12\x12\n" +
	"\x04Code\x18\x02 \x01(\x05R\x04Code\x12\x16\n" +
	"\x06Openid\x18\x01 \x01(\tR\x06Openid\"K\n" +
	"\x1dGetUserAlipayMpOpenidResponse\x12\x12\n" +
	"\x04Code\x18\x02 \x01(\x05R\x04Code\x12\x16\n" +
	"\x06Openid\x18\x01 \x01(\tR\x06Openid\"@\n" +
	"\x14GetUserPhoneResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x14\n" +
	"\x05Phone\x18\x02 \x01(\tR\x05Phone\"3\n" +
	"\x17UserInfoSuccessResponse\x12\x18\n" +
	"\aSuccess\x18\x01 \x01(\bR\aSuccess\".\n" +
	"\x14UserInfoByteResponse\x12\x16\n" +
	"\x06Result\x18\x01 \x01(\fR\x06Result\"D\n" +
	"\x14SyncUserRolesRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\x12\x14\n" +
	"\x05Roles\x18\x02 \x01(\tR\x05Roles\"1\n" +
	"\x15SyncUserRolesResponse\x12\x18\n" +
	"\aSuccess\x18\x01 \x01(\bR\aSuccess2\xcb\x06\n" +
	"\bUserInfo\x12?\n" +
	"\vGetUserInfo\x12\x16.pb.GetUserInfoRequest\x1a\x18.pb.UserInfoByteResponse\x12I\n" +
	"\x10BatchGetUserInfo\x12\x1b.pb.BatchGetUserInfoRequest\x1a\x18.pb.UserInfoByteResponse\x12P\n" +
	"\x11GetUserPlatformId\x12\x1c.pb.GetUserPlatformIdRequest\x1a\x1d.pb.GetUserPlatformIdResponse\x12F\n" +
	"\x10IsIdentification\x12\x15.pb.UserInfoIdRequest\x1a\x1b.pb.UserInfoSuccessResponse\x12T\n" +
	"\x11GetWechatJsOpenid\x12\x1c.pb.GetWechatJsOpenidRequest\x1a!.pb.GetUserWechatJsOpenidResponse\x12Q\n" +
	"\x15GetUserWechatMpOpenid\x12\x15.pb.UserInfoIdRequest\x1a!.pb.GetUserWechatJsOpenidResponse\x12Q\n" +
	"\x15GetUserAlipayMpOpenid\x12\x15.pb.UserInfoIdRequest\x1a!.pb.GetUserAlipayMpOpenidResponse\x12Y\n" +
	"\x19GetMerchantWechatMpOpenid\x12\x15.pb.UserInfoIdRequest\x1a%.pb.GetMerchantWechatMPOpenidResponse\x12?\n" +
	"\fGetUserPhone\x12\x15.pb.UserInfoIdRequest\x1a\x18.pb.GetUserPhoneResponse\x12;\n" +
	"\n" +
	"IsRoleUsed\x12\x15.pb.IsRoleUsedRequest\x1a\x16.pb.IsRoleUsedResponse\x12D\n" +
	"\rSyncUserRoles\x12\x18.pb.SyncUserRolesRequest\x1a\x19.pb.SyncUserRolesResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_user_info_proto_rawDescOnce sync.Once
	file_user_info_proto_rawDescData []byte
)

func file_user_info_proto_rawDescGZIP() []byte {
	file_user_info_proto_rawDescOnce.Do(func() {
		file_user_info_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_user_info_proto_rawDesc), len(file_user_info_proto_rawDesc)))
	})
	return file_user_info_proto_rawDescData
}

var file_user_info_proto_msgTypes = make([]protoimpl.MessageInfo, 16)
var file_user_info_proto_goTypes = []any{
	(*UserInfoIdRequest)(nil),
	(*GetUserInfoRequest)(nil),
	(*BatchGetUserInfoRequest)(nil),
	(*GetWechatJsOpenidRequest)(nil),
	(*GetUserPlatformIdRequest)(nil),
	(*IsRoleUsedRequest)(nil),
	(*IsRoleUsedResponse)(nil),
	(*GetUserPlatformIdResponse)(nil),
	(*GetUserWechatJsOpenidResponse)(nil),
	(*GetMerchantWechatMPOpenidResponse)(nil),
	(*GetUserAlipayMpOpenidResponse)(nil),
	(*GetUserPhoneResponse)(nil),
	(*UserInfoSuccessResponse)(nil),
	(*UserInfoByteResponse)(nil),
	(*SyncUserRolesRequest)(nil),
	(*SyncUserRolesResponse)(nil),
}
var file_user_info_proto_depIdxs = []int32{
	0,
	0,
	1,
	2,
	4,
	0,
	3,
	0,
	0,
	0,
	0,
	5,
	14,
	13,
	13,
	7,
	12,
	8,
	8,
	10,
	9,
	11,
	6,
	15,
	13,
	2,
	2,
	2,
	0,
}

func init() { file_user_info_proto_init() }
func file_user_info_proto_init() {
	if File_user_info_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_user_info_proto_rawDesc), len(file_user_info_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   16,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_user_info_proto_goTypes,
		DependencyIndexes: file_user_info_proto_depIdxs,
		MessageInfos:      file_user_info_proto_msgTypes,
	}.Build()
	File_user_info_proto = out.File
	file_user_info_proto_goTypes = nil
	file_user_info_proto_depIdxs = nil
}
