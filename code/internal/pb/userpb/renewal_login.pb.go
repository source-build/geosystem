package userpb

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

type ReissueTokenRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	EnvType       string                 `protobuf:"bytes,1,opt,name=EnvType,proto3" json:"EnvType,omitempty"`
	UserId        string                 `protobuf:"bytes,2,opt,name=UserId,proto3" json:"UserId,omitempty"`
	PlatformId    string                 `protobuf:"bytes,3,opt,name=PlatformId,proto3" json:"PlatformId,omitempty"`
	OldToken      string                 `protobuf:"bytes,4,opt,name=OldToken,proto3" json:"OldToken,omitempty"`
	TenantId      string                 `protobuf:"bytes,5,opt,name=TenantId,proto3" json:"TenantId,omitempty"`
	ExpireTime    int64                  `protobuf:"varint,6,opt,name=ExpireTime,proto3" json:"ExpireTime,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReissueTokenRequest) Reset() {
	*x = ReissueTokenRequest{}
	mi := &file_renewal_login_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReissueTokenRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReissueTokenRequest) ProtoMessage() {}

func (x *ReissueTokenRequest) ProtoReflect() protoreflect.Message {
	mi := &file_renewal_login_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ReissueTokenRequest) Descriptor() ([]byte, []int) {
	return file_renewal_login_proto_rawDescGZIP(), []int{0}
}

func (x *ReissueTokenRequest) GetEnvType() string {
	if x != nil {
		return x.EnvType
	}
	return ""
}

func (x *ReissueTokenRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *ReissueTokenRequest) GetPlatformId() string {
	if x != nil {
		return x.PlatformId
	}
	return ""
}

func (x *ReissueTokenRequest) GetOldToken() string {
	if x != nil {
		return x.OldToken
	}
	return ""
}

func (x *ReissueTokenRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

func (x *ReissueTokenRequest) GetExpireTime() int64 {
	if x != nil {
		return x.ExpireTime
	}
	return 0
}

type ReissueTokenResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Token         string                 `protobuf:"bytes,3,opt,name=token,proto3" json:"token,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReissueTokenResponse) Reset() {
	*x = ReissueTokenResponse{}
	mi := &file_renewal_login_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReissueTokenResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReissueTokenResponse) ProtoMessage() {}

func (x *ReissueTokenResponse) ProtoReflect() protoreflect.Message {
	mi := &file_renewal_login_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ReissueTokenResponse) Descriptor() ([]byte, []int) {
	return file_renewal_login_proto_rawDescGZIP(), []int{1}
}

func (x *ReissueTokenResponse) GetToken() string {
	if x != nil {
		return x.Token
	}
	return ""
}

var File_renewal_login_proto protoreflect.FileDescriptor

const file_renewal_login_proto_rawDesc = "" +
	"\n" +
	"\x13renewal_login.proto\x12\x02pb\"\xbf\x01\n" +
	"\x13ReissueTokenRequest\x12\x18\n" +
	"\aEnvType\x18\x01 \x01(\tR\aEnvType\x12\x16\n" +
	"\x06UserId\x18\x02 \x01(\tR\x06UserId\x12\x1e\n" +
	"\n" +
	"PlatformId\x18\x03 \x01(\tR\n" +
	"PlatformId\x12\x1a\n" +
	"\bOldToken\x18\x04 \x01(\tR\bOldToken\x12\x1a\n" +
	"\bTenantId\x18\x05 \x01(\tR\bTenantId\x12\x1e\n" +
	"\n" +
	"ExpireTime\x18\x06 \x01(\x03R\n" +
	"ExpireTime\",\n" +
	"\x14ReissueTokenResponse\x12\x14\n" +
	"\x05token\x18\x03 \x01(\tR\x05token2Q\n" +
	"\fRenewalLogin\x12A\n" +
	"\fReissueToken\x12\x17.pb.ReissueTokenRequest\x1a\x18.pb.ReissueTokenResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_renewal_login_proto_rawDescOnce sync.Once
	file_renewal_login_proto_rawDescData []byte
)

func file_renewal_login_proto_rawDescGZIP() []byte {
	file_renewal_login_proto_rawDescOnce.Do(func() {
		file_renewal_login_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_renewal_login_proto_rawDesc), len(file_renewal_login_proto_rawDesc)))
	})
	return file_renewal_login_proto_rawDescData
}

var file_renewal_login_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_renewal_login_proto_goTypes = []any{
	(*ReissueTokenRequest)(nil),
	(*ReissueTokenResponse)(nil),
}
var file_renewal_login_proto_depIdxs = []int32{
	0,
	1,
	1,
	0,
	0,
	0,
	0,
}

func init() { file_renewal_login_proto_init() }
func file_renewal_login_proto_init() {
	if File_renewal_login_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_renewal_login_proto_rawDesc), len(file_renewal_login_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_renewal_login_proto_goTypes,
		DependencyIndexes: file_renewal_login_proto_depIdxs,
		MessageInfos:      file_renewal_login_proto_msgTypes,
	}.Build()
	File_renewal_login_proto = out.File
	file_renewal_login_proto_goTypes = nil
	file_renewal_login_proto_depIdxs = nil
}
