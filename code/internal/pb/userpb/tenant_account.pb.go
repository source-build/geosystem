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

type CheckTenantBalanceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	Amount        float64                `protobuf:"fixed64,2,opt,name=Amount,proto3" json:"Amount,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckTenantBalanceRequest) Reset() {
	*x = CheckTenantBalanceRequest{}
	mi := &file_tenant_account_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckTenantBalanceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckTenantBalanceRequest) ProtoMessage() {}

func (x *CheckTenantBalanceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_account_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckTenantBalanceRequest) Descriptor() ([]byte, []int) {
	return file_tenant_account_proto_rawDescGZIP(), []int{0}
}

func (x *CheckTenantBalanceRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *CheckTenantBalanceRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

type CheckTenantBalanceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Sufficient    bool                   `protobuf:"varint,2,opt,name=Sufficient,proto3" json:"Sufficient,omitempty"`
	Balance       float64                `protobuf:"fixed64,3,opt,name=Balance,proto3" json:"Balance,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckTenantBalanceResponse) Reset() {
	*x = CheckTenantBalanceResponse{}
	mi := &file_tenant_account_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckTenantBalanceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckTenantBalanceResponse) ProtoMessage() {}

func (x *CheckTenantBalanceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_account_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckTenantBalanceResponse) Descriptor() ([]byte, []int) {
	return file_tenant_account_proto_rawDescGZIP(), []int{1}
}

func (x *CheckTenantBalanceResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *CheckTenantBalanceResponse) GetSufficient() bool {
	if x != nil {
		return x.Sufficient
	}
	return false
}

func (x *CheckTenantBalanceResponse) GetBalance() float64 {
	if x != nil {
		return x.Balance
	}
	return 0
}

type TenantPowerRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	OperatorId    uint64                 `protobuf:"varint,2,opt,name=OperatorId,proto3" json:"OperatorId,omitempty"`
	Amount        float64                `protobuf:"fixed64,3,opt,name=Amount,proto3" json:"Amount,omitempty"`
	Subject       string                 `protobuf:"bytes,4,opt,name=Subject,proto3" json:"Subject,omitempty"`
	BizType       string                 `protobuf:"bytes,5,opt,name=BizType,proto3" json:"BizType,omitempty"`
	BizId         string                 `protobuf:"bytes,6,opt,name=BizId,proto3" json:"BizId,omitempty"`
	Remarks       string                 `protobuf:"bytes,7,opt,name=Remarks,proto3" json:"Remarks,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *TenantPowerRequest) Reset() {
	*x = TenantPowerRequest{}
	mi := &file_tenant_account_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *TenantPowerRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*TenantPowerRequest) ProtoMessage() {}

func (x *TenantPowerRequest) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_account_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*TenantPowerRequest) Descriptor() ([]byte, []int) {
	return file_tenant_account_proto_rawDescGZIP(), []int{2}
}

func (x *TenantPowerRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *TenantPowerRequest) GetOperatorId() uint64 {
	if x != nil {
		return x.OperatorId
	}
	return 0
}

func (x *TenantPowerRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

func (x *TenantPowerRequest) GetSubject() string {
	if x != nil {
		return x.Subject
	}
	return ""
}

func (x *TenantPowerRequest) GetBizType() string {
	if x != nil {
		return x.BizType
	}
	return ""
}

func (x *TenantPowerRequest) GetBizId() string {
	if x != nil {
		return x.BizId
	}
	return ""
}

func (x *TenantPowerRequest) GetRemarks() string {
	if x != nil {
		return x.Remarks
	}
	return ""
}

type TenantPowerResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *TenantPowerResponse) Reset() {
	*x = TenantPowerResponse{}
	mi := &file_tenant_account_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *TenantPowerResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*TenantPowerResponse) ProtoMessage() {}

func (x *TenantPowerResponse) ProtoReflect() protoreflect.Message {
	mi := &file_tenant_account_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*TenantPowerResponse) Descriptor() ([]byte, []int) {
	return file_tenant_account_proto_rawDescGZIP(), []int{3}
}

func (x *TenantPowerResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

var File_tenant_account_proto protoreflect.FileDescriptor

const file_tenant_account_proto_rawDesc = "" +
	"\n" +
	"\x14tenant_account.proto\x12\x02pb\"O\n" +
	"\x19CheckTenantBalanceRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x16\n" +
	"\x06Amount\x18\x02 \x01(\x01R\x06Amount\"j\n" +
	"\x1aCheckTenantBalanceResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x1e\n" +
	"\n" +
	"Sufficient\x18\x02 \x01(\bR\n" +
	"Sufficient\x12\x18\n" +
	"\aBalance\x18\x03 \x01(\x01R\aBalance\"\xcc\x01\n" +
	"\x12TenantPowerRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x1e\n" +
	"\n" +
	"OperatorId\x18\x02 \x01(\x04R\n" +
	"OperatorId\x12\x16\n" +
	"\x06Amount\x18\x03 \x01(\x01R\x06Amount\x12\x18\n" +
	"\aSubject\x18\x04 \x01(\tR\aSubject\x12\x18\n" +
	"\aBizType\x18\x05 \x01(\tR\aBizType\x12\x14\n" +
	"\x05BizId\x18\x06 \x01(\tR\x05BizId\x12\x18\n" +
	"\aRemarks\x18\a \x01(\tR\aRemarks\")\n" +
	"\x13TenantPowerResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code2\xb9\x02\n" +
	"\rTenantAccount\x12S\n" +
	"\x12CheckTenantBalance\x12\x1d.pb.CheckTenantBalanceRequest\x1a\x1e.pb.CheckTenantBalanceResponse\x12B\n" +
	"\x0fTenantPreDeduct\x12\x16.pb.TenantPowerRequest\x1a\x17.pb.TenantPowerResponse\x12H\n" +
	"\x15ReturnTenantPreDeduct\x12\x16.pb.TenantPowerRequest\x1a\x17.pb.TenantPowerResponse\x12E\n" +
	"\x12DeductTenantFrozen\x12\x16.pb.TenantPowerRequest\x1a\x17.pb.TenantPowerResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_tenant_account_proto_rawDescOnce sync.Once
	file_tenant_account_proto_rawDescData []byte
)

func file_tenant_account_proto_rawDescGZIP() []byte {
	file_tenant_account_proto_rawDescOnce.Do(func() {
		file_tenant_account_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_tenant_account_proto_rawDesc), len(file_tenant_account_proto_rawDesc)))
	})
	return file_tenant_account_proto_rawDescData
}

var file_tenant_account_proto_msgTypes = make([]protoimpl.MessageInfo, 4)
var file_tenant_account_proto_goTypes = []any{
	(*CheckTenantBalanceRequest)(nil),
	(*CheckTenantBalanceResponse)(nil),
	(*TenantPowerRequest)(nil),
	(*TenantPowerResponse)(nil),
}
var file_tenant_account_proto_depIdxs = []int32{
	0,
	2,
	2,
	2,
	1,
	3,
	3,
	3,
	4,
	0,
	0,
	0,
	0,
}

func init() { file_tenant_account_proto_init() }
func file_tenant_account_proto_init() {
	if File_tenant_account_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_tenant_account_proto_rawDesc), len(file_tenant_account_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   4,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_tenant_account_proto_goTypes,
		DependencyIndexes: file_tenant_account_proto_depIdxs,
		MessageInfos:      file_tenant_account_proto_msgTypes,
	}.Build()
	File_tenant_account_proto = out.File
	file_tenant_account_proto_goTypes = nil
	file_tenant_account_proto_depIdxs = nil
}
