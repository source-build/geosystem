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

type BatchGetTenantInfoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantIds     []string               `protobuf:"bytes,1,rep,name=TenantIds,proto3" json:"TenantIds,omitempty"`
	Fields        string                 `protobuf:"bytes,2,opt,name=Fields,proto3" json:"Fields,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *BatchGetTenantInfoRequest) Reset() {
	*x = BatchGetTenantInfoRequest{}
	mi := &file_tenant_info_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *BatchGetTenantInfoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*BatchGetTenantInfoRequest) ProtoMessage() {}

func (x *BatchGetTenantInfoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_info_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*BatchGetTenantInfoRequest) Descriptor() ([]byte, []int) {
	return file_tenant_info_proto_rawDescGZIP(), []int{0}
}

func (x *BatchGetTenantInfoRequest) GetTenantIds() []string {
	if x != nil {
		return x.TenantIds
	}
	return nil
}

func (x *BatchGetTenantInfoRequest) GetFields() string {
	if x != nil {
		return x.Fields
	}
	return ""
}

type TenantInfoByteResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Result        []byte                 `protobuf:"bytes,1,opt,name=Result,proto3" json:"Result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *TenantInfoByteResponse) Reset() {
	*x = TenantInfoByteResponse{}
	mi := &file_tenant_info_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *TenantInfoByteResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*TenantInfoByteResponse) ProtoMessage() {}

func (x *TenantInfoByteResponse) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_info_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*TenantInfoByteResponse) Descriptor() ([]byte, []int) {
	return file_tenant_info_proto_rawDescGZIP(), []int{1}
}

func (x *TenantInfoByteResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

type ListNotificationTenantsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListNotificationTenantsRequest) Reset() {
	*x = ListNotificationTenantsRequest{}
	mi := &file_tenant_info_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListNotificationTenantsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListNotificationTenantsRequest) ProtoMessage() {}

func (x *ListNotificationTenantsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_info_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListNotificationTenantsRequest) Descriptor() ([]byte, []int) {
	return file_tenant_info_proto_rawDescGZIP(), []int{2}
}

type NotificationTenant struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	TenantName    string                 `protobuf:"bytes,2,opt,name=TenantName,proto3" json:"TenantName,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *NotificationTenant) Reset() {
	*x = NotificationTenant{}
	mi := &file_tenant_info_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *NotificationTenant) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*NotificationTenant) ProtoMessage() {}

func (x *NotificationTenant) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_info_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*NotificationTenant) Descriptor() ([]byte, []int) {
	return file_tenant_info_proto_rawDescGZIP(), []int{3}
}

func (x *NotificationTenant) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *NotificationTenant) GetTenantName() string {
	if x != nil {
		return x.TenantName
	}
	return ""
}

type ListNotificationTenantsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Tenants       []*NotificationTenant  `protobuf:"bytes,1,rep,name=Tenants,proto3" json:"Tenants,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListNotificationTenantsResponse) Reset() {
	*x = ListNotificationTenantsResponse{}
	mi := &file_tenant_info_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListNotificationTenantsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListNotificationTenantsResponse) ProtoMessage() {}

func (x *ListNotificationTenantsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_info_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListNotificationTenantsResponse) Descriptor() ([]byte, []int) {
	return file_tenant_info_proto_rawDescGZIP(), []int{4}
}

func (x *ListNotificationTenantsResponse) GetTenants() []*NotificationTenant {
	if x != nil {
		return x.Tenants
	}
	return nil
}

var File_tenant_info_proto protoreflect.FileDescriptor

const file_tenant_info_proto_rawDesc = "" +
	"\n" +
	"\x11tenant_info.proto\x12\x02pb\"Q\n" +
	"\x19BatchGetTenantInfoRequest\x12\x1c\n" +
	"\tTenantIds\x18\x01 \x03(\tR\tTenantIds\x12\x16\n" +
	"\x06Fields\x18\x02 \x01(\tR\x06Fields\"0\n" +
	"\x16TenantInfoByteResponse\x12\x16\n" +
	"\x06Result\x18\x01 \x01(\fR\x06Result\" \n" +
	"\x1eListNotificationTenantsRequest\"P\n" +
	"\x12NotificationTenant\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x1e\n" +
	"\n" +
	"TenantName\x18\x02 \x01(\tR\n" +
	"TenantName\"S\n" +
	"\x1fListNotificationTenantsResponse\x120\n" +
	"\aTenants\x18\x01 \x03(\v2\x16.pb.NotificationTenantR\aTenants2\xc1\x01\n" +
	"\n" +
	"TenantInfo\x12b\n" +
	"\x17ListNotificationTenants\x12\".pb.ListNotificationTenantsRequest\x1a#.pb.ListNotificationTenantsResponse\x12O\n" +
	"\x12BatchGetTenantInfo\x12\x1d.pb.BatchGetTenantInfoRequest\x1a\x1a.pb.TenantInfoByteResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_tenant_info_proto_rawDescOnce sync.Once
	file_tenant_info_proto_rawDescData []byte
)

func file_tenant_info_proto_rawDescGZIP() []byte {
	file_tenant_info_proto_rawDescOnce.Do(func() {
		file_tenant_info_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_tenant_info_proto_rawDesc), len(file_tenant_info_proto_rawDesc)))
	})
	return file_tenant_info_proto_rawDescData
}

var file_tenant_info_proto_msgTypes = make([]protoimpl.MessageInfo, 5)
var file_tenant_info_proto_goTypes = []any{
	(*BatchGetTenantInfoRequest)(nil),
	(*TenantInfoByteResponse)(nil),
	(*ListNotificationTenantsRequest)(nil),
	(*NotificationTenant)(nil),
	(*ListNotificationTenantsResponse)(nil),
}
var file_tenant_info_proto_depIdxs = []int32{
	3,
	2,
	0,
	4,
	1,
	3,
	1,
	1,
	1,
	0,
}

func init() { file_tenant_info_proto_init() }
func file_tenant_info_proto_init() {
	if File_tenant_info_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_tenant_info_proto_rawDesc), len(file_tenant_info_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   5,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_tenant_info_proto_goTypes,
		DependencyIndexes: file_tenant_info_proto_depIdxs,
		MessageInfos:      file_tenant_info_proto_msgTypes,
	}.Build()
	File_tenant_info_proto = out.File
	file_tenant_info_proto_goTypes = nil
	file_tenant_info_proto_depIdxs = nil
}
