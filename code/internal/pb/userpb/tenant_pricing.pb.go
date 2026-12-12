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

type GetTenantPricingRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	Key           string                 `protobuf:"bytes,2,opt,name=Key,proto3" json:"Key,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetTenantPricingRequest) Reset() {
	*x = GetTenantPricingRequest{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetTenantPricingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTenantPricingRequest) ProtoMessage() {}

func (x *GetTenantPricingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetTenantPricingRequest) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{0}
}

func (x *GetTenantPricingRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *GetTenantPricingRequest) GetKey() string {
	if x != nil {
		return x.Key
	}
	return ""
}

type GetTenantPricingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Value         float64                `protobuf:"fixed64,2,opt,name=Value,proto3" json:"Value,omitempty"`
	Exists        bool                   `protobuf:"varint,3,opt,name=Exists,proto3" json:"Exists,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetTenantPricingResponse) Reset() {
	*x = GetTenantPricingResponse{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetTenantPricingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTenantPricingResponse) ProtoMessage() {}

func (x *GetTenantPricingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetTenantPricingResponse) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{1}
}

func (x *GetTenantPricingResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetTenantPricingResponse) GetValue() float64 {
	if x != nil {
		return x.Value
	}
	return 0
}

func (x *GetTenantPricingResponse) GetExists() bool {
	if x != nil {
		return x.Exists
	}
	return false
}

type GetAllTenantPricingRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllTenantPricingRequest) Reset() {
	*x = GetAllTenantPricingRequest{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllTenantPricingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllTenantPricingRequest) ProtoMessage() {}

func (x *GetAllTenantPricingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllTenantPricingRequest) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{2}
}

func (x *GetAllTenantPricingRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

type TenantPricingItem struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Key           string                 `protobuf:"bytes,1,opt,name=Key,proto3" json:"Key,omitempty"`
	Value         float64                `protobuf:"fixed64,2,opt,name=Value,proto3" json:"Value,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *TenantPricingItem) Reset() {
	*x = TenantPricingItem{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *TenantPricingItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*TenantPricingItem) ProtoMessage() {}

func (x *TenantPricingItem) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*TenantPricingItem) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{3}
}

func (x *TenantPricingItem) GetKey() string {
	if x != nil {
		return x.Key
	}
	return ""
}

func (x *TenantPricingItem) GetValue() float64 {
	if x != nil {
		return x.Value
	}
	return 0
}

type GetAllTenantPricingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Items         []*TenantPricingItem   `protobuf:"bytes,2,rep,name=Items,proto3" json:"Items,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAllTenantPricingResponse) Reset() {
	*x = GetAllTenantPricingResponse{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAllTenantPricingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAllTenantPricingResponse) ProtoMessage() {}

func (x *GetAllTenantPricingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetAllTenantPricingResponse) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{4}
}

func (x *GetAllTenantPricingResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetAllTenantPricingResponse) GetItems() []*TenantPricingItem {
	if x != nil {
		return x.Items
	}
	return nil
}

type GetTenantPricingBatchRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	Keys          []string               `protobuf:"bytes,2,rep,name=Keys,proto3" json:"Keys,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetTenantPricingBatchRequest) Reset() {
	*x = GetTenantPricingBatchRequest{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetTenantPricingBatchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTenantPricingBatchRequest) ProtoMessage() {}

func (x *GetTenantPricingBatchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetTenantPricingBatchRequest) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{5}
}

func (x *GetTenantPricingBatchRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *GetTenantPricingBatchRequest) GetKeys() []string {
	if x != nil {
		return x.Keys
	}
	return nil
}

type GetTenantPricingBatchResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Values        map[string]float64     `protobuf:"bytes,2,rep,name=Values,proto3" json:"Values,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"fixed64,2,opt,name=value"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetTenantPricingBatchResponse) Reset() {
	*x = GetTenantPricingBatchResponse{}
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetTenantPricingBatchResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetTenantPricingBatchResponse) ProtoMessage() {}

func (x *GetTenantPricingBatchResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_user_rpc_proto_tenant_pricing_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetTenantPricingBatchResponse) Descriptor() ([]byte, []int) {
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP(), []int{6}
}

func (x *GetTenantPricingBatchResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetTenantPricingBatchResponse) GetValues() map[string]float64 {
	if x != nil {
		return x.Values
	}
	return nil
}

var File_service_user_rpc_proto_tenant_pricing_proto protoreflect.FileDescriptor

const file_service_user_rpc_proto_tenant_pricing_proto_rawDesc = "" +
	"\n" +
	"+service/user/rpc/proto/tenant_pricing.proto\x12\x02pb\"G\n" +
	"\x17GetTenantPricingRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x10\n" +
	"\x03Key\x18\x02 \x01(\tR\x03Key\"\\\n" +
	"\x18GetTenantPricingResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x14\n" +
	"\x05Value\x18\x02 \x01(\x01R\x05Value\x12\x16\n" +
	"\x06Exists\x18\x03 \x01(\bR\x06Exists\"8\n" +
	"\x1aGetAllTenantPricingRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\";\n" +
	"\x11TenantPricingItem\x12\x10\n" +
	"\x03Key\x18\x01 \x01(\tR\x03Key\x12\x14\n" +
	"\x05Value\x18\x02 \x01(\x01R\x05Value\"^\n" +
	"\x1bGetAllTenantPricingResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12+\n" +
	"\x05Items\x18\x02 \x03(\v2\x15.pb.TenantPricingItemR\x05Items\"N\n" +
	"\x1cGetTenantPricingBatchRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x12\n" +
	"\x04Keys\x18\x02 \x03(\tR\x04Keys\"\xb5\x01\n" +
	"\x1dGetTenantPricingBatchResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12E\n" +
	"\x06Values\x18\x02 \x03(\v2-.pb.GetTenantPricingBatchResponse.ValuesEntryR\x06Values\x1a9\n" +
	"\vValuesEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\x01R\x05value:\x028\x012\x94\x02\n" +
	"\rTenantPricing\x12M\n" +
	"\x10GetTenantPricing\x12\x1b.pb.GetTenantPricingRequest\x1a\x1c.pb.GetTenantPricingResponse\x12V\n" +
	"\x13GetAllTenantPricing\x12\x1e.pb.GetAllTenantPricingRequest\x1a\x1f.pb.GetAllTenantPricingResponse\x12\\\n" +
	"\x15GetTenantPricingBatch\x12 .pb.GetTenantPricingBatchRequest\x1a!.pb.GetTenantPricingBatchResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_service_user_rpc_proto_tenant_pricing_proto_rawDescOnce sync.Once
	file_service_user_rpc_proto_tenant_pricing_proto_rawDescData []byte
)

func file_service_user_rpc_proto_tenant_pricing_proto_rawDescGZIP() []byte {
	file_service_user_rpc_proto_tenant_pricing_proto_rawDescOnce.Do(func() {
		file_service_user_rpc_proto_tenant_pricing_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_service_user_rpc_proto_tenant_pricing_proto_rawDesc), len(file_service_user_rpc_proto_tenant_pricing_proto_rawDesc)))
	})
	return file_service_user_rpc_proto_tenant_pricing_proto_rawDescData
}

var file_service_user_rpc_proto_tenant_pricing_proto_msgTypes = make([]protoimpl.MessageInfo, 8)
var file_service_user_rpc_proto_tenant_pricing_proto_goTypes = []any{
	(*GetTenantPricingRequest)(nil),
	(*GetTenantPricingResponse)(nil),
	(*GetAllTenantPricingRequest)(nil),
	(*TenantPricingItem)(nil),
	(*GetAllTenantPricingResponse)(nil),
	(*GetTenantPricingBatchRequest)(nil),
	(*GetTenantPricingBatchResponse)(nil),
	nil,
}
var file_service_user_rpc_proto_tenant_pricing_proto_depIdxs = []int32{
	3,
	7,
	0,
	2,
	5,
	1,
	4,
	6,
	5,
	2,
	2,
	2,
	0,
}

func init() { file_service_user_rpc_proto_tenant_pricing_proto_init() }
func file_service_user_rpc_proto_tenant_pricing_proto_init() {
	if File_service_user_rpc_proto_tenant_pricing_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_service_user_rpc_proto_tenant_pricing_proto_rawDesc), len(file_service_user_rpc_proto_tenant_pricing_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   8,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_service_user_rpc_proto_tenant_pricing_proto_goTypes,
		DependencyIndexes: file_service_user_rpc_proto_tenant_pricing_proto_depIdxs,
		MessageInfos:      file_service_user_rpc_proto_tenant_pricing_proto_msgTypes,
	}.Build()
	File_service_user_rpc_proto_tenant_pricing_proto = out.File
	file_service_user_rpc_proto_tenant_pricing_proto_goTypes = nil
	file_service_user_rpc_proto_tenant_pricing_proto_depIdxs = nil
}
