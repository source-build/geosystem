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

type UserSettingItem struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Key           string                 `protobuf:"bytes,1,opt,name=Key,proto3" json:"Key,omitempty"`
	Value         string                 `protobuf:"bytes,2,opt,name=Value,proto3" json:"Value,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserSettingItem) Reset() {
	*x = UserSettingItem{}
	mi := &file_user_setting_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserSettingItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserSettingItem) ProtoMessage() {}

func (x *UserSettingItem) ProtoReflect() protoreflect.Message {
	mi := &file_user_setting_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UserSettingItem) Descriptor() ([]byte, []int) {
	return file_user_setting_proto_rawDescGZIP(), []int{0}
}

func (x *UserSettingItem) GetKey() string {
	if x != nil {
		return x.Key
	}
	return ""
}

func (x *UserSettingItem) GetValue() string {
	if x != nil {
		return x.Value
	}
	return ""
}

type GetUserSettingRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Key           string                 `protobuf:"bytes,2,opt,name=Key,proto3" json:"Key,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserSettingRequest) Reset() {
	*x = GetUserSettingRequest{}
	mi := &file_user_setting_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserSettingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserSettingRequest) ProtoMessage() {}

func (x *GetUserSettingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_setting_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserSettingRequest) Descriptor() ([]byte, []int) {
	return file_user_setting_proto_rawDescGZIP(), []int{1}
}

func (x *GetUserSettingRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *GetUserSettingRequest) GetKey() string {
	if x != nil {
		return x.Key
	}
	return ""
}

type GetUserSettingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Value         string                 `protobuf:"bytes,2,opt,name=Value,proto3" json:"Value,omitempty"`
	Exists        bool                   `protobuf:"varint,3,opt,name=Exists,proto3" json:"Exists,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserSettingResponse) Reset() {
	*x = GetUserSettingResponse{}
	mi := &file_user_setting_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserSettingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserSettingResponse) ProtoMessage() {}

func (x *GetUserSettingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_setting_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserSettingResponse) Descriptor() ([]byte, []int) {
	return file_user_setting_proto_rawDescGZIP(), []int{2}
}

func (x *GetUserSettingResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetUserSettingResponse) GetValue() string {
	if x != nil {
		return x.Value
	}
	return ""
}

func (x *GetUserSettingResponse) GetExists() bool {
	if x != nil {
		return x.Exists
	}
	return false
}

type GetAllUserSettingsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Fields        []string               `protobuf:"bytes,2,rep,name=Fields,proto3" json:"Fields,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllUserSettingsRequest) Reset() {
	*x = GetAllUserSettingsRequest{}
	mi := &file_user_setting_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllUserSettingsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllUserSettingsRequest) ProtoMessage() {}

func (x *GetAllUserSettingsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_setting_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllUserSettingsRequest) Descriptor() ([]byte, []int) {
	return file_user_setting_proto_rawDescGZIP(), []int{3}
}

func (x *GetAllUserSettingsRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *GetAllUserSettingsRequest) GetFields() []string {
	if x != nil {
		return x.Fields
	}
	return nil
}

type GetAllUserSettingsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Settings      []*UserSettingItem     `protobuf:"bytes,2,rep,name=Settings,proto3" json:"Settings,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllUserSettingsResponse) Reset() {
	*x = GetAllUserSettingsResponse{}
	mi := &file_user_setting_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllUserSettingsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllUserSettingsResponse) ProtoMessage() {}

func (x *GetAllUserSettingsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_setting_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllUserSettingsResponse) Descriptor() ([]byte, []int) {
	return file_user_setting_proto_rawDescGZIP(), []int{4}
}

func (x *GetAllUserSettingsResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetAllUserSettingsResponse) GetSettings() []*UserSettingItem {
	if x != nil {
		return x.Settings
	}
	return nil
}

var File_user_setting_proto protoreflect.FileDescriptor

const file_user_setting_proto_rawDesc = "" +
	"\n" +
	"\x12user_setting.proto\x12\x02pb\"9\n" +
	"\x0fUserSettingItem\x12\x10\n" +
	"\x03Key\x18\x01 \x01(\tR\x03Key\x12\x14\n" +
	"\x05Value\x18\x02 \x01(\tR\x05Value\"A\n" +
	"\x15GetUserSettingRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\x12\x10\n" +
	"\x03Key\x18\x02 \x01(\tR\x03Key\"Z\n" +
	"\x16GetUserSettingResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x14\n" +
	"\x05Value\x18\x02 \x01(\tR\x05Value\x12\x16\n" +
	"\x06Exists\x18\x03 \x01(\bR\x06Exists\"K\n" +
	"\x19GetAllUserSettingsRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\x12\x16\n" +
	"\x06Fields\x18\x02 \x03(\tR\x06Fields\"a\n" +
	"\x1aGetAllUserSettingsResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12/\n" +
	"\bSettings\x18\x02 \x03(\v2\x13.pb.UserSettingItemR\bSettings2\xab\x01\n" +
	"\vUserSetting\x12G\n" +
	"\x0eGetUserSetting\x12\x19.pb.GetUserSettingRequest\x1a\x1a.pb.GetUserSettingResponse\x12S\n" +
	"\x12GetAllUserSettings\x12\x1d.pb.GetAllUserSettingsRequest\x1a\x1e.pb.GetAllUserSettingsResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_user_setting_proto_rawDescOnce sync.Once
	file_user_setting_proto_rawDescData []byte
)

func file_user_setting_proto_rawDescGZIP() []byte {
	file_user_setting_proto_rawDescOnce.Do(func() {
		file_user_setting_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_user_setting_proto_rawDesc), len(file_user_setting_proto_rawDesc)))
	})
	return file_user_setting_proto_rawDescData
}

var file_user_setting_proto_msgTypes = make([]protoimpl.MessageInfo, 5)
var file_user_setting_proto_goTypes = []any{
	(*UserSettingItem)(nil),
	(*GetUserSettingRequest)(nil),
	(*GetUserSettingResponse)(nil),
	(*GetAllUserSettingsRequest)(nil),
	(*GetAllUserSettingsResponse)(nil),
}
var file_user_setting_proto_depIdxs = []int32{
	0,
	1,
	3,
	2,
	4,
	3,
	1,
	1,
	1,
	0,
}

func init() { file_user_setting_proto_init() }
func file_user_setting_proto_init() {
	if File_user_setting_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_user_setting_proto_rawDesc), len(file_user_setting_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   5,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_user_setting_proto_goTypes,
		DependencyIndexes: file_user_setting_proto_depIdxs,
		MessageInfos:      file_user_setting_proto_msgTypes,
	}.Build()
	File_user_setting_proto = out.File
	file_user_setting_proto_goTypes = nil
	file_user_setting_proto_depIdxs = nil
}
