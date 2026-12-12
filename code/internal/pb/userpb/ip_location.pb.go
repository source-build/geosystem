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

type GetIpLocationRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Ip            string                 `protobuf:"bytes,1,opt,name=Ip,proto3" json:"Ip,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetIpLocationRequest) Reset() {
	*x = GetIpLocationRequest{}
	mi := &file_ip_location_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetIpLocationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetIpLocationRequest) ProtoMessage() {}

func (x *GetIpLocationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_ip_location_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetIpLocationRequest) Descriptor() ([]byte, []int) {
	return file_ip_location_proto_rawDescGZIP(), []int{0}
}

func (x *GetIpLocationRequest) GetIp() string {
	if x != nil {
		return x.Ip
	}
	return ""
}

type GetIpLocationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Country       string                 `protobuf:"bytes,1,opt,name=Country,proto3" json:"Country,omitempty"`
	Provinces     string                 `protobuf:"bytes,2,opt,name=Provinces,proto3" json:"Provinces,omitempty"`
	City          string                 `protobuf:"bytes,3,opt,name=City,proto3" json:"City,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetIpLocationResponse) Reset() {
	*x = GetIpLocationResponse{}
	mi := &file_ip_location_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetIpLocationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetIpLocationResponse) ProtoMessage() {}

func (x *GetIpLocationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_ip_location_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetIpLocationResponse) Descriptor() ([]byte, []int) {
	return file_ip_location_proto_rawDescGZIP(), []int{1}
}

func (x *GetIpLocationResponse) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *GetIpLocationResponse) GetProvinces() string {
	if x != nil {
		return x.Provinces
	}
	return ""
}

func (x *GetIpLocationResponse) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

var File_ip_location_proto protoreflect.FileDescriptor

const file_ip_location_proto_rawDesc = "" +
	"\n" +
	"\x11ip_location.proto\x12\x02pb\"&\n" +
	"\x14GetIpLocationRequest\x12\x0e\n" +
	"\x02Ip\x18\x01 \x01(\tR\x02Ip\"c\n" +
	"\x15GetIpLocationResponse\x12\x18\n" +
	"\aCountry\x18\x01 \x01(\tR\aCountry\x12\x1c\n" +
	"\tProvinces\x18\x02 \x01(\tR\tProvinces\x12\x12\n" +
	"\x04City\x18\x03 \x01(\tR\x04City2R\n" +
	"\n" +
	"IpLocation\x12D\n" +
	"\rGetIpLocation\x12\x18.pb.GetIpLocationRequest\x1a\x19.pb.GetIpLocationResponseB\n" +
	"Z\b.;userpbb\x06proto3"

var (
	file_ip_location_proto_rawDescOnce sync.Once
	file_ip_location_proto_rawDescData []byte
)

func file_ip_location_proto_rawDescGZIP() []byte {
	file_ip_location_proto_rawDescOnce.Do(func() {
		file_ip_location_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_ip_location_proto_rawDesc), len(file_ip_location_proto_rawDesc)))
	})
	return file_ip_location_proto_rawDescData
}

var file_ip_location_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_ip_location_proto_goTypes = []any{
	(*GetIpLocationRequest)(nil),
	(*GetIpLocationResponse)(nil),
}
var file_ip_location_proto_depIdxs = []int32{
	0,
	1,
	1,
	0,
	0,
	0,
	0,
}

func init() { file_ip_location_proto_init() }
func file_ip_location_proto_init() {
	if File_ip_location_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_ip_location_proto_rawDesc), len(file_ip_location_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_ip_location_proto_goTypes,
		DependencyIndexes: file_ip_location_proto_depIdxs,
		MessageInfos:      file_ip_location_proto_msgTypes,
	}.Build()
	File_ip_location_proto = out.File
	file_ip_location_proto_goTypes = nil
	file_ip_location_proto_depIdxs = nil
}
