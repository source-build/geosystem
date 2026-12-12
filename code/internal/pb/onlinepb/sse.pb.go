package onlinepb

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

type GetUserOnlineInfoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Uids          []string               `protobuf:"bytes,1,rep,name=Uids,proto3" json:"Uids,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserOnlineInfoRequest) Reset() {
	*x = GetUserOnlineInfoRequest{}
	mi := &file_sse_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserOnlineInfoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserOnlineInfoRequest) ProtoMessage() {}

func (x *GetUserOnlineInfoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_sse_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserOnlineInfoRequest) Descriptor() ([]byte, []int) {
	return file_sse_proto_rawDescGZIP(), []int{0}
}

func (x *GetUserOnlineInfoRequest) GetUids() []string {
	if x != nil {
		return x.Uids
	}
	return nil
}

type GetUserOnlineInfoResponse struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	UserOnlineInfos map[string]int64       `protobuf:"bytes,1,rep,name=UserOnlineInfos,proto3" json:"UserOnlineInfos,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"varint,2,opt,name=value"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *GetUserOnlineInfoResponse) Reset() {
	*x = GetUserOnlineInfoResponse{}
	mi := &file_sse_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserOnlineInfoResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserOnlineInfoResponse) ProtoMessage() {}

func (x *GetUserOnlineInfoResponse) ProtoReflect() protoreflect.Message {
	mi := &file_sse_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetUserOnlineInfoResponse) Descriptor() ([]byte, []int) {
	return file_sse_proto_rawDescGZIP(), []int{1}
}

func (x *GetUserOnlineInfoResponse) GetUserOnlineInfos() map[string]int64 {
	if x != nil {
		return x.UserOnlineInfos
	}
	return nil
}

var File_sse_proto protoreflect.FileDescriptor

const file_sse_proto_rawDesc = "" +
	"\n" +
	"\tsse.proto\x12\x02pb\".\n" +
	"\x18GetUserOnlineInfoRequest\x12\x12\n" +
	"\x04Uids\x18\x01 \x03(\tR\x04Uids\"\xbd\x01\n" +
	"\x19GetUserOnlineInfoResponse\x12\\\n" +
	"\x0fUserOnlineInfos\x18\x01 \x03(\v22.pb.GetUserOnlineInfoResponse.UserOnlineInfosEntryR\x0fUserOnlineInfos\x1aB\n" +
	"\x14UserOnlineInfosEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\x03R\x05value:\x028\x012W\n" +
	"\x03Sse\x12P\n" +
	"\x11GetUserOnlineInfo\x12\x1c.pb.GetUserOnlineInfoRequest\x1a\x1d.pb.GetUserOnlineInfoResponseB\fZ\n" +
	".;onlinepbb\x06proto3"

var (
	file_sse_proto_rawDescOnce sync.Once
	file_sse_proto_rawDescData []byte
)

func file_sse_proto_rawDescGZIP() []byte {
	file_sse_proto_rawDescOnce.Do(func() {
		file_sse_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_sse_proto_rawDesc), len(file_sse_proto_rawDesc)))
	})
	return file_sse_proto_rawDescData
}

var file_sse_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_sse_proto_goTypes = []any{
	(*GetUserOnlineInfoRequest)(nil),
	(*GetUserOnlineInfoResponse)(nil),
	nil,
}
var file_sse_proto_depIdxs = []int32{
	2,
	0,
	1,
	2,
	1,
	1,
	1,
	0,
}

func init() { file_sse_proto_init() }
func file_sse_proto_init() {
	if File_sse_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_sse_proto_rawDesc), len(file_sse_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_sse_proto_goTypes,
		DependencyIndexes: file_sse_proto_depIdxs,
		MessageInfos:      file_sse_proto_msgTypes,
	}.Build()
	File_sse_proto = out.File
	file_sse_proto_goTypes = nil
	file_sse_proto_depIdxs = nil
}
