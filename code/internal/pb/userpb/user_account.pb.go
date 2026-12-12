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

type CheckBalanceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Amount        float64                `protobuf:"fixed64,2,opt,name=Amount,proto3" json:"Amount,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckBalanceRequest) Reset() {
	*x = CheckBalanceRequest{}
	mi := &file_user_account_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckBalanceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckBalanceRequest) ProtoMessage() {}

func (x *CheckBalanceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckBalanceRequest) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{0}
}

func (x *CheckBalanceRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *CheckBalanceRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

type CheckBalanceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Sufficient    bool                   `protobuf:"varint,2,opt,name=Sufficient,proto3" json:"Sufficient,omitempty"`
	Balance       float64                `protobuf:"fixed64,3,opt,name=Balance,proto3" json:"Balance,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CheckBalanceResponse) Reset() {
	*x = CheckBalanceResponse{}
	mi := &file_user_account_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckBalanceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckBalanceResponse) ProtoMessage() {}

func (x *CheckBalanceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CheckBalanceResponse) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{1}
}

func (x *CheckBalanceResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *CheckBalanceResponse) GetSufficient() bool {
	if x != nil {
		return x.Sufficient
	}
	return false
}

func (x *CheckBalanceResponse) GetBalance() float64 {
	if x != nil {
		return x.Balance
	}
	return 0
}

type GetBalanceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetBalanceRequest) Reset() {
	*x = GetBalanceRequest{}
	mi := &file_user_account_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetBalanceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetBalanceRequest) ProtoMessage() {}

func (x *GetBalanceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetBalanceRequest) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{2}
}

func (x *GetBalanceRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

type GetBalanceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	Balance       float64                `protobuf:"fixed64,2,opt,name=Balance,proto3" json:"Balance,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetBalanceResponse) Reset() {
	*x = GetBalanceResponse{}
	mi := &file_user_account_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetBalanceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetBalanceResponse) ProtoMessage() {}

func (x *GetBalanceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetBalanceResponse) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{3}
}

func (x *GetBalanceResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetBalanceResponse) GetBalance() float64 {
	if x != nil {
		return x.Balance
	}
	return 0
}

type PreDeductRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        uint64                 `protobuf:"varint,1,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Amount        float64                `protobuf:"fixed64,2,opt,name=Amount,proto3" json:"Amount,omitempty"`
	Subject       string                 `protobuf:"bytes,3,opt,name=Subject,proto3" json:"Subject,omitempty"`
	BizType       string                 `protobuf:"bytes,4,opt,name=BizType,proto3" json:"BizType,omitempty"`
	BizId         string                 `protobuf:"bytes,5,opt,name=BizId,proto3" json:"BizId,omitempty"`
	Remarks       string                 `protobuf:"bytes,6,opt,name=Remarks,proto3" json:"Remarks,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PreDeductRequest) Reset() {
	*x = PreDeductRequest{}
	mi := &file_user_account_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PreDeductRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PreDeductRequest) ProtoMessage() {}

func (x *PreDeductRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PreDeductRequest) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{4}
}

func (x *PreDeductRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *PreDeductRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

func (x *PreDeductRequest) GetSubject() string {
	if x != nil {
		return x.Subject
	}
	return ""
}

func (x *PreDeductRequest) GetBizType() string {
	if x != nil {
		return x.BizType
	}
	return ""
}

func (x *PreDeductRequest) GetBizId() string {
	if x != nil {
		return x.BizId
	}
	return ""
}

func (x *PreDeductRequest) GetRemarks() string {
	if x != nil {
		return x.Remarks
	}
	return ""
}

type PreDeductResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PreDeductResponse) Reset() {
	*x = PreDeductResponse{}
	mi := &file_user_account_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PreDeductResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PreDeductResponse) ProtoMessage() {}

func (x *PreDeductResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PreDeductResponse) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{5}
}

func (x *PreDeductResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

type SubmissionRefundPowerRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	TenantId      string                 `protobuf:"bytes,1,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	UserId        uint64                 `protobuf:"varint,2,opt,name=UserId,proto3" json:"UserId,omitempty"`
	Amount        float64                `protobuf:"fixed64,3,opt,name=Amount,proto3" json:"Amount,omitempty"`
	Subject       string                 `protobuf:"bytes,4,opt,name=Subject,proto3" json:"Subject,omitempty"`
	BizType       string                 `protobuf:"bytes,5,opt,name=BizType,proto3" json:"BizType,omitempty"`
	BizId         string                 `protobuf:"bytes,6,opt,name=BizId,proto3" json:"BizId,omitempty"`
	OperationId   string                 `protobuf:"bytes,7,opt,name=OperationId,proto3" json:"OperationId,omitempty"`
	Remarks       string                 `protobuf:"bytes,8,opt,name=Remarks,proto3" json:"Remarks,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubmissionRefundPowerRequest) Reset() {
	*x = SubmissionRefundPowerRequest{}
	mi := &file_user_account_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmissionRefundPowerRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmissionRefundPowerRequest) ProtoMessage() {}

func (x *SubmissionRefundPowerRequest) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmissionRefundPowerRequest) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{6}
}

func (x *SubmissionRefundPowerRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *SubmissionRefundPowerRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

func (x *SubmissionRefundPowerRequest) GetAmount() float64 {
	if x != nil {
		return x.Amount
	}
	return 0
}

func (x *SubmissionRefundPowerRequest) GetSubject() string {
	if x != nil {
		return x.Subject
	}
	return ""
}

func (x *SubmissionRefundPowerRequest) GetBizType() string {
	if x != nil {
		return x.BizType
	}
	return ""
}

func (x *SubmissionRefundPowerRequest) GetBizId() string {
	if x != nil {
		return x.BizId
	}
	return ""
}

func (x *SubmissionRefundPowerRequest) GetOperationId() string {
	if x != nil {
		return x.OperationId
	}
	return ""
}

func (x *SubmissionRefundPowerRequest) GetRemarks() string {
	if x != nil {
		return x.Remarks
	}
	return ""
}

type SubmissionRefundPowerResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=Code,proto3" json:"Code,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubmissionRefundPowerResponse) Reset() {
	*x = SubmissionRefundPowerResponse{}
	mi := &file_user_account_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmissionRefundPowerResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmissionRefundPowerResponse) ProtoMessage() {}

func (x *SubmissionRefundPowerResponse) ProtoReflect() protoreflect.Message {
	mi := &file_user_account_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmissionRefundPowerResponse) Descriptor() ([]byte, []int) {
	return file_user_account_proto_rawDescGZIP(), []int{7}
}

func (x *SubmissionRefundPowerResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

var File_user_account_proto protoreflect.FileDescriptor

const file_user_account_proto_rawDesc = "" +
	"\n" +
	"\x12user_account.proto\x12\x02pb\"E\n" +
	"\x13CheckBalanceRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\x12\x16\n" +
	"\x06Amount\x18\x02 \x01(\x01R\x06Amount\"d\n" +
	"\x14CheckBalanceResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x1e\n" +
	"\n" +
	"Sufficient\x18\x02 \x01(\bR\n" +
	"Sufficient\x12\x18\n" +
	"\aBalance\x18\x03 \x01(\x01R\aBalance\"+\n" +
	"\x11GetBalanceRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\"B\n" +
	"\x12GetBalanceResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\x12\x18\n" +
	"\aBalance\x18\x02 \x01(\x01R\aBalance\"\xa6\x01\n" +
	"\x10PreDeductRequest\x12\x16\n" +
	"\x06UserId\x18\x01 \x01(\x04R\x06UserId\x12\x16\n" +
	"\x06Amount\x18\x02 \x01(\x01R\x06Amount\x12\x18\n" +
	"\aSubject\x18\x03 \x01(\tR\aSubject\x12\x18\n" +
	"\aBizType\x18\x04 \x01(\tR\aBizType\x12\x14\n" +
	"\x05BizId\x18\x05 \x01(\tR\x05BizId\x12\x18\n" +
	"\aRemarks\x18\x06 \x01(\tR\aRemarks\"'\n" +
	"\x11PreDeductResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code\"\xf0\x01\n" +
	"\x1cSubmissionRefundPowerRequest\x12\x1a\n" +
	"\bTenantId\x18\x01 \x01(\tR\bTenantId\x12\x16\n" +
	"\x06UserId\x18\x02 \x01(\x04R\x06UserId\x12\x16\n" +
	"\x06Amount\x18\x03 \x01(\x01R\x06Amount\x12\x18\n" +
	"\aSubject\x18\x04 \x01(\tR\aSubject\x12\x18\n" +
	"\aBizType\x18\x05 \x01(\tR\aBizType\x12\x14\n" +
	"\x05BizId\x18\x06 \x01(\tR\x05BizId\x12 \n" +
	"\vOperationId\x18\a \x01(\tR\vOperationId\x12\x18\n" +
	"\aRemarks\x18\b \x01(\tR\aRemarks\"3\n" +
	"\x1dSubmissionRefundPowerResponse\x12\x12\n" +
	"\x04Code\x18\x01 \x01(\x05R\x04Code2\xe4\x04\n" +
	"\vUserAccount\x12A\n" +
	"\fCheckBalance\x12\x17.pb.CheckBalanceRequest\x1a\x18.pb.CheckBalanceResponse\x12;\n" +
	"\n" +
	"GetBalance\x12\x15.pb.GetBalanceRequest\x1a\x16.pb.GetBalanceResponse\x128\n" +
	"\tPreDeduct\x12\x14.pb.PreDeductRequest\x1a\x15.pb.PreDeductResponse\x12>\n" +
	"\x0fReturnPreDeduct\x12\x14.pb.PreDeductRequest\x1a\x15.pb.PreDeductResponse\x12;\n" +
	"\fDeductFrozen\x12\x14.pb.PreDeductRequest\x1a\x15.pb.PreDeductResponse\x12^\n" +
	"\x17FreezeTenantRefundPower\x12 .pb.SubmissionRefundPowerRequest\x1a!.pb.SubmissionRefundPowerResponse\x12_\n" +
	"\x18ReleaseTenantRefundPower\x12 .pb.SubmissionRefundPowerRequest\x1a!.pb.SubmissionRefundPowerResponse\x12]\n" +
	"\x16SettleSubmissionRefund\x12 .pb.SubmissionRefundPowerRequest\x1a!.pb.SubmissionRefundPowerResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_user_account_proto_rawDescOnce sync.Once
	file_user_account_proto_rawDescData []byte
)

func file_user_account_proto_rawDescGZIP() []byte {
	file_user_account_proto_rawDescOnce.Do(func() {
		file_user_account_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_user_account_proto_rawDesc), len(file_user_account_proto_rawDesc)))
	})
	return file_user_account_proto_rawDescData
}

var file_user_account_proto_msgTypes = make([]protoimpl.MessageInfo, 8)
var file_user_account_proto_goTypes = []any{
	(*CheckBalanceRequest)(nil),
	(*CheckBalanceResponse)(nil),
	(*GetBalanceRequest)(nil),
	(*GetBalanceResponse)(nil),
	(*PreDeductRequest)(nil),
	(*PreDeductResponse)(nil),
	(*SubmissionRefundPowerRequest)(nil),
	(*SubmissionRefundPowerResponse)(nil),
}
var file_user_account_proto_depIdxs = []int32{
	0,
	2,
	4,
	4,
	4,
	6,
	6,
	6,
	1,
	3,
	5,
	5,
	5,
	7,
	7,
	7,
	8,
	0,
	0,
	0,
	0,
}

func init() { file_user_account_proto_init() }
func file_user_account_proto_init() {
	if File_user_account_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_user_account_proto_rawDesc), len(file_user_account_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   8,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_user_account_proto_goTypes,
		DependencyIndexes: file_user_account_proto_depIdxs,
		MessageInfos:      file_user_account_proto_msgTypes,
	}.Build()
	File_user_account_proto = out.File
	file_user_account_proto_goTypes = nil
	file_user_account_proto_depIdxs = nil
}
