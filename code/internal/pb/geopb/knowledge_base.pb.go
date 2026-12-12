package geopb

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

type GetKnowledgeSnapshotRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	KnowledgeBaseId uint64                 `protobuf:"varint,1,opt,name=knowledge_base_id,json=knowledgeBaseId,proto3" json:"knowledge_base_id,omitempty"`
	TenantId        string                 `protobuf:"bytes,2,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId          uint64                 `protobuf:"varint,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *GetKnowledgeSnapshotRequest) Reset() {
	*x = GetKnowledgeSnapshotRequest{}
	mi := &file_knowledge_base_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetKnowledgeSnapshotRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetKnowledgeSnapshotRequest) ProtoMessage() {}

func (x *GetKnowledgeSnapshotRequest) ProtoReflect() protoreflect.Message {
	mi := &file_knowledge_base_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetKnowledgeSnapshotRequest) Descriptor() ([]byte, []int) {
	return file_knowledge_base_proto_rawDescGZIP(), []int{0}
}

func (x *GetKnowledgeSnapshotRequest) GetKnowledgeBaseId() uint64 {
	if x != nil {
		return x.KnowledgeBaseId
	}
	return 0
}

func (x *GetKnowledgeSnapshotRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *GetKnowledgeSnapshotRequest) GetUserId() uint64 {
	if x != nil {
		return x.UserId
	}
	return 0
}

type GetKnowledgeSnapshotResponse struct {
	state            protoimpl.MessageState `protogen:"open.v1"`
	Code             int32                  `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
	KnowledgeBaseId  uint64                 `protobuf:"varint,2,opt,name=knowledge_base_id,json=knowledgeBaseId,proto3" json:"knowledge_base_id,omitempty"`
	Name             string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	CompanyName      string                 `protobuf:"bytes,4,opt,name=company_name,json=companyName,proto3" json:"company_name,omitempty"`
	BrandName        string                 `protobuf:"bytes,5,opt,name=brand_name,json=brandName,proto3" json:"brand_name,omitempty"`
	BrandKeywords    string                 `protobuf:"bytes,6,opt,name=brand_keywords,json=brandKeywords,proto3" json:"brand_keywords,omitempty"`
	ProductService   string                 `protobuf:"bytes,7,opt,name=product_service,json=productService,proto3" json:"product_service,omitempty"`
	ProductFeatures  string                 `protobuf:"bytes,8,opt,name=product_features,json=productFeatures,proto3" json:"product_features,omitempty"`
	BrandStory       string                 `protobuf:"bytes,9,opt,name=brand_story,json=brandStory,proto3" json:"brand_story,omitempty"`
	UserPainPoints   string                 `protobuf:"bytes,10,opt,name=user_pain_points,json=userPainPoints,proto3" json:"user_pain_points,omitempty"`
	TrustEndorsement string                 `protobuf:"bytes,11,opt,name=trust_endorsement,json=trustEndorsement,proto3" json:"trust_endorsement,omitempty"`
	CustomerCases    string                 `protobuf:"bytes,12,opt,name=customer_cases,json=customerCases,proto3" json:"customer_cases,omitempty"`
	OtherInfo        string                 `protobuf:"bytes,13,opt,name=other_info,json=otherInfo,proto3" json:"other_info,omitempty"`
	unknownFields    protoimpl.UnknownFields
	sizeCache        protoimpl.SizeCache
}

func (x *GetKnowledgeSnapshotResponse) Reset() {
	*x = GetKnowledgeSnapshotResponse{}
	mi := &file_knowledge_base_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetKnowledgeSnapshotResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetKnowledgeSnapshotResponse) ProtoMessage() {}

func (x *GetKnowledgeSnapshotResponse) ProtoReflect() protoreflect.Message {
	mi := &file_knowledge_base_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetKnowledgeSnapshotResponse) Descriptor() ([]byte, []int) {
	return file_knowledge_base_proto_rawDescGZIP(), []int{1}
}

func (x *GetKnowledgeSnapshotResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *GetKnowledgeSnapshotResponse) GetKnowledgeBaseId() uint64 {
	if x != nil {
		return x.KnowledgeBaseId
	}
	return 0
}

func (x *GetKnowledgeSnapshotResponse) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetCompanyName() string {
	if x != nil {
		return x.CompanyName
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetBrandName() string {
	if x != nil {
		return x.BrandName
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetBrandKeywords() string {
	if x != nil {
		return x.BrandKeywords
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetProductService() string {
	if x != nil {
		return x.ProductService
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetProductFeatures() string {
	if x != nil {
		return x.ProductFeatures
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetBrandStory() string {
	if x != nil {
		return x.BrandStory
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetUserPainPoints() string {
	if x != nil {
		return x.UserPainPoints
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetTrustEndorsement() string {
	if x != nil {
		return x.TrustEndorsement
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetCustomerCases() string {
	if x != nil {
		return x.CustomerCases
	}
	return ""
}

func (x *GetKnowledgeSnapshotResponse) GetOtherInfo() string {
	if x != nil {
		return x.OtherInfo
	}
	return ""
}

var File_knowledge_base_proto protoreflect.FileDescriptor

const file_knowledge_base_proto_rawDesc = "" +
	"\n" +
	"\x14knowledge_base.proto\x12\x02pb\"\x7f\n" +
	"\x1bGetKnowledgeSnapshotRequest\x12*\n" +
	"\x11knowledge_base_id\x18\x01 \x01(\x04R\x0fknowledgeBaseId\x12\x1b\n" +
	"\ttenant_id\x18\x02 \x01(\tR\btenantId\x12\x17\n" +
	"\auser_id\x18\x03 \x01(\x04R\x06userId\"\xed\x03\n" +
	"\x1cGetKnowledgeSnapshotResponse\x12\x12\n" +
	"\x04code\x18\x01 \x01(\x05R\x04code\x12*\n" +
	"\x11knowledge_base_id\x18\x02 \x01(\x04R\x0fknowledgeBaseId\x12\x12\n" +
	"\x04name\x18\x03 \x01(\tR\x04name\x12!\n" +
	"\fcompany_name\x18\x04 \x01(\tR\vcompanyName\x12\x1d\n" +
	"\n" +
	"brand_name\x18\x05 \x01(\tR\tbrandName\x12%\n" +
	"\x0ebrand_keywords\x18\x06 \x01(\tR\rbrandKeywords\x12'\n" +
	"\x0fproduct_service\x18\a \x01(\tR\x0eproductService\x12)\n" +
	"\x10product_features\x18\b \x01(\tR\x0fproductFeatures\x12\x1f\n" +
	"\vbrand_story\x18\t \x01(\tR\n" +
	"brandStory\x12(\n" +
	"\x10user_pain_points\x18\n" +
	" \x01(\tR\x0euserPainPoints\x12+\n" +
	"\x11trust_endorsement\x18\v \x01(\tR\x10trustEndorsement\x12%\n" +
	"\x0ecustomer_cases\x18\f \x01(\tR\rcustomerCases\x12\x1d\n" +
	"\n" +
	"other_info\x18\r \x01(\tR\totherInfo2j\n" +
	"\rKnowledgeBase\x12Y\n" +
	"\x14GetKnowledgeSnapshot\x12\x1f.pb.GetKnowledgeSnapshotRequest\x1a .pb.GetKnowledgeSnapshotResponseB\tZ\a.;geopbb\x06proto3"

var (
	file_knowledge_base_proto_rawDescOnce sync.Once
	file_knowledge_base_proto_rawDescData []byte
)

func file_knowledge_base_proto_rawDescGZIP() []byte {
	file_knowledge_base_proto_rawDescOnce.Do(func() {
		file_knowledge_base_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_knowledge_base_proto_rawDesc), len(file_knowledge_base_proto_rawDesc)))
	})
	return file_knowledge_base_proto_rawDescData
}

var file_knowledge_base_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_knowledge_base_proto_goTypes = []any{
	(*GetKnowledgeSnapshotRequest)(nil),
	(*GetKnowledgeSnapshotResponse)(nil),
}
var file_knowledge_base_proto_depIdxs = []int32{
	0,
	1,
	1,
	0,
	0,
	0,
	0,
}

func init() { file_knowledge_base_proto_init() }
func file_knowledge_base_proto_init() {
	if File_knowledge_base_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_knowledge_base_proto_rawDesc), len(file_knowledge_base_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_knowledge_base_proto_goTypes,
		DependencyIndexes: file_knowledge_base_proto_depIdxs,
		MessageInfos:      file_knowledge_base_proto_msgTypes,
	}.Build()
	File_knowledge_base_proto = out.File
	file_knowledge_base_proto_goTypes = nil
	file_knowledge_base_proto_depIdxs = nil
}
