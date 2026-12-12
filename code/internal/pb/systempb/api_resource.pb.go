package systempb

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type ApiRouteItem struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Path          string                 `protobuf:"bytes,1,opt,name=path,proto3" json:"path,omitempty"`
	Method        string                 `protobuf:"bytes,2,opt,name=method,proto3" json:"method,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ApiRouteItem) Reset() {
	*x = ApiRouteItem{}
	mi := &file_api_resource_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ApiRouteItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ApiRouteItem) ProtoMessage() {}

func (x *ApiRouteItem) ProtoReflect() protoreflect.Message {
	mi := &file_api_resource_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ApiRouteItem) Descriptor() ([]byte, []int) {
	return file_api_resource_proto_rawDescGZIP(), []int{0}
}

func (x *ApiRouteItem) GetPath() string {
	if x != nil {
		return x.Path
	}
	return ""
}

func (x *ApiRouteItem) GetMethod() string {
	if x != nil {
		return x.Method
	}
	return ""
}

type ReportApiRoutesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Service       string                 `protobuf:"bytes,1,opt,name=service,proto3" json:"service,omitempty"`
	Routes        []*ApiRouteItem        `protobuf:"bytes,2,rep,name=routes,proto3" json:"routes,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReportApiRoutesRequest) Reset() {
	*x = ReportApiRoutesRequest{}
	mi := &file_api_resource_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReportApiRoutesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReportApiRoutesRequest) ProtoMessage() {}

func (x *ReportApiRoutesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_api_resource_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ReportApiRoutesRequest) Descriptor() ([]byte, []int) {
	return file_api_resource_proto_rawDescGZIP(), []int{1}
}

func (x *ReportApiRoutesRequest) GetService() string {
	if x != nil {
		return x.Service
	}
	return ""
}

func (x *ReportApiRoutesRequest) GetRoutes() []*ApiRouteItem {
	if x != nil {
		return x.Routes
	}
	return nil
}

type GetApiRoutesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Result        []byte                 `protobuf:"bytes,1,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetApiRoutesResponse) Reset() {
	*x = GetApiRoutesResponse{}
	mi := &file_api_resource_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetApiRoutesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetApiRoutesResponse) ProtoMessage() {}

func (x *GetApiRoutesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_api_resource_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetApiRoutesResponse) Descriptor() ([]byte, []int) {
	return file_api_resource_proto_rawDescGZIP(), []int{2}
}

func (x *GetApiRoutesResponse) GetResult() []byte {
	if x != nil {
		return x.Result
	}
	return nil
}

var File_api_resource_proto protoreflect.FileDescriptor

const file_api_resource_proto_rawDesc = "" +
	"\n" +
	"\x12api_resource.proto\x12\x02pb\x1a\x1bgoogle/protobuf/empty.proto\":\n" +
	"\fApiRouteItem\x12\x12\n" +
	"\x04path\x18\x01 \x01(\tR\x04path\x12\x16\n" +
	"\x06method\x18\x02 \x01(\tR\x06method\"\\\n" +
	"\x16ReportApiRoutesRequest\x12\x18\n" +
	"\aservice\x18\x01 \x01(\tR\aservice\x12(\n" +
	"\x06routes\x18\x02 \x03(\v2\x10.pb.ApiRouteItemR\x06routes\".\n" +
	"\x14GetApiRoutesResponse\x12\x16\n" +
	"\x06result\x18\x01 \x01(\fR\x06result2\x96\x01\n" +
	"\vApiResource\x12E\n" +
	"\x0freportApiRoutes\x12\x1a.pb.ReportApiRoutesRequest\x1a\x16.google.protobuf.Empty\x12@\n" +
	"\fgetApiRoutes\x12\x16.google.protobuf.Empty\x1a\x18.pb.GetApiRoutesResponseB\fZ\n" +
	".;systempbb\x06proto3"

var (
	file_api_resource_proto_rawDescOnce sync.Once
	file_api_resource_proto_rawDescData []byte
)

func file_api_resource_proto_rawDescGZIP() []byte {
	file_api_resource_proto_rawDescOnce.Do(func() {
		file_api_resource_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_api_resource_proto_rawDesc), len(file_api_resource_proto_rawDesc)))
	})
	return file_api_resource_proto_rawDescData
}

var file_api_resource_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_api_resource_proto_goTypes = []any{
	(*ApiRouteItem)(nil),
	(*ReportApiRoutesRequest)(nil),
	(*GetApiRoutesResponse)(nil),
	(*emptypb.Empty)(nil),
}
var file_api_resource_proto_depIdxs = []int32{
	0,
	1,
	3,
	3,
	2,
	3,
	1,
	1,
	1,
	0,
}

func init() { file_api_resource_proto_init() }
func file_api_resource_proto_init() {
	if File_api_resource_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_api_resource_proto_rawDesc), len(file_api_resource_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_api_resource_proto_goTypes,
		DependencyIndexes: file_api_resource_proto_depIdxs,
		MessageInfos:      file_api_resource_proto_msgTypes,
	}.Build()
	File_api_resource_proto = out.File
	file_api_resource_proto_goTypes = nil
	file_api_resource_proto_depIdxs = nil
}
