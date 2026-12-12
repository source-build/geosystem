package systempb

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type CommonRoleIdRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CommonRoleIdRequest) Reset() {
	*x = CommonRoleIdRequest{}
	mi := &file_role_manage_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CommonRoleIdRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CommonRoleIdRequest) ProtoMessage() {}

func (x *CommonRoleIdRequest) ProtoReflect() protoreflect.Message {
	mi := &file_role_manage_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CommonRoleIdRequest) Descriptor() ([]byte, []int) {
	return file_role_manage_proto_rawDescGZIP(), []int{0}
}

func (x *CommonRoleIdRequest) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

type CommonRoleAliasRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Alias         string                 `protobuf:"bytes,1,opt,name=alias,proto3" json:"alias,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CommonRoleAliasRequest) Reset() {
	*x = CommonRoleAliasRequest{}
	mi := &file_role_manage_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CommonRoleAliasRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CommonRoleAliasRequest) ProtoMessage() {}

func (x *CommonRoleAliasRequest) ProtoReflect() protoreflect.Message {
	mi := &file_role_manage_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CommonRoleAliasRequest) Descriptor() ([]byte, []int) {
	return file_role_manage_proto_rawDescGZIP(), []int{1}
}

func (x *CommonRoleAliasRequest) GetAlias() string {
	if x != nil {
		return x.Alias
	}
	return ""
}

type CheckRoleExistRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Role          string                 `protobuf:"bytes,1,opt,name=role,proto3" json:"role,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckRoleExistRequest) Reset() {
	*x = CheckRoleExistRequest{}
	mi := &file_role_manage_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckRoleExistRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckRoleExistRequest) ProtoMessage() {}

func (x *CheckRoleExistRequest) ProtoReflect() protoreflect.Message {
	mi := &file_role_manage_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckRoleExistRequest) Descriptor() ([]byte, []int) {
	return file_role_manage_proto_rawDescGZIP(), []int{2}
}

func (x *CheckRoleExistRequest) GetRole() string {
	if x != nil {
		return x.Role
	}
	return ""
}

type CheckRoleExistResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Exist         bool                   `protobuf:"varint,1,opt,name=exist,proto3" json:"exist,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckRoleExistResponse) Reset() {
	*x = CheckRoleExistResponse{}
	mi := &file_role_manage_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckRoleExistResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckRoleExistResponse) ProtoMessage() {}

func (x *CheckRoleExistResponse) ProtoReflect() protoreflect.Message {
	mi := &file_role_manage_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckRoleExistResponse) Descriptor() ([]byte, []int) {
	return file_role_manage_proto_rawDescGZIP(), []int{3}
}

func (x *CheckRoleExistResponse) GetExist() bool {
	if x != nil {
		return x.Exist
	}
	return false
}

type CommonRoleManageResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Result        []byte                 `protobuf:"bytes,3,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CommonRoleManageResponse) Reset() {
	*x = CommonRoleManageResponse{}
	mi := &file_role_manage_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CommonRoleManageResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CommonRoleManageResponse) ProtoMessage() {}

func (x *CommonRoleManageResponse) ProtoReflect() protoreflect.Message {
	mi := &file_role_manage_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CommonRoleManageResponse) Descriptor() ([]byte, []int) {
	return file_role_manage_proto_rawDescGZIP(), []int{4}
}

func (x *CommonRoleManageResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

var File_role_manage_proto protoreflect.FileDescriptor

const file_role_manage_proto_rawDesc = "" +
	"\n" +
	"\x11role_manage.proto\x12\x02pb\"%\n" +
	"\x13CommonRoleIdRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x04R\x02id\".\n" +
	"\x16CommonRoleAliasRequest\x12\x14\n" +
	"\x05alias\x18\x01 \x01(\tR\x05alias\"+\n" +
	"\x15CheckRoleExistRequest\x12\x12\n" +
	"\x04role\x18\x01 \x01(\tR\x04role\".\n" +
	"\x16CheckRoleExistResponse\x12\x14\n" +
	"\x05exist\x18\x01 \x01(\bR\x05exist\"2\n" +
	"\x18CommonRoleManageResponse\x12\x16\n" +
	"\x06result\x18\x03 \x01(\fR\x06result2\xb6\x02\n" +
	"\n" +
	"RoleManage\x12H\n" +
	"\x0fgetRoleInfoById\x12\x17.pb.CommonRoleIdRequest\x1a\x1c.pb.CommonRoleManageResponse\x12N\n" +
	"\x12getRoleInfoByAlias\x12\x1a.pb.CommonRoleAliasRequest\x1a\x1c.pb.CommonRoleManageResponse\x12E\n" +
	"\fgetRolesById\x12\x17.pb.CommonRoleIdRequest\x1a\x1c.pb.CommonRoleManageResponse\x12G\n" +
	"\x0echeckRoleExist\x12\x19.pb.CheckRoleExistRequest\x1a\x1a.pb.CheckRoleExistResponseB\fZ\n" +
	".;systempbb\x06proto3"

var (
	file_role_manage_proto_rawDescOnce sync.Once
	file_role_manage_proto_rawDescData []byte
)

func file_role_manage_proto_rawDescGZIP() []byte {
	file_role_manage_proto_rawDescOnce.Do(func() {
		file_role_manage_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_role_manage_proto_rawDesc), len(file_role_manage_proto_rawDesc)))
	})
	return file_role_manage_proto_rawDescData
}

var file_role_manage_proto_msgTypes = make([]protoimpl.MessageInfo, 5)
var file_role_manage_proto_goTypes = []any{
	(*CommonRoleIdRequest)(nil),
	(*CommonRoleAliasRequest)(nil),
	(*CheckRoleExistRequest)(nil),
	(*CheckRoleExistResponse)(nil),
	(*CommonRoleManageResponse)(nil),
}
var file_role_manage_proto_depIdxs = []int32{
	0,
	1,
	0,
	2,
	4,
	4,
	4,
	3,
	4,
	0,
	0,
	0,
	0,
}

func init() { file_role_manage_proto_init() }
func file_role_manage_proto_init() {
	if File_role_manage_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_role_manage_proto_rawDesc), len(file_role_manage_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   5,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_role_manage_proto_goTypes,
		DependencyIndexes: file_role_manage_proto_depIdxs,
		MessageInfos:      file_role_manage_proto_msgTypes,
	}.Build()
	File_role_manage_proto = out.File
	file_role_manage_proto_goTypes = nil
	file_role_manage_proto_depIdxs = nil
}
