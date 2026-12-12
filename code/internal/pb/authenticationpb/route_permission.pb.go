package authenticationpb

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

type EnforceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Sub           string                 `protobuf:"bytes,1,opt,name=sub,proto3" json:"sub,omitempty"`
	Obj           string                 `protobuf:"bytes,2,opt,name=obj,proto3" json:"obj,omitempty"`
	Act           string                 `protobuf:"bytes,3,opt,name=act,proto3" json:"act,omitempty"`
	SubType       string                 `protobuf:"bytes,4,opt,name=subType,proto3" json:"subType,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *EnforceRequest) Reset() {
	*x = EnforceRequest{}
	mi := &file_route_permission_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *EnforceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*EnforceRequest) ProtoMessage() {}

func (x *EnforceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_route_permission_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*EnforceRequest) Descriptor() ([]byte, []int) {
	return file_route_permission_proto_rawDescGZIP(), []int{0}
}

func (x *EnforceRequest) GetSub() string {
	if x != nil {
		return x.Sub
	}
	return ""
}

func (x *EnforceRequest) GetObj() string {
	if x != nil {
		return x.Obj
	}
	return ""
}

func (x *EnforceRequest) GetAct() string {
	if x != nil {
		return x.Act
	}
	return ""
}

func (x *EnforceRequest) GetSubType() string {
	if x != nil {
		return x.SubType
	}
	return ""
}

type DistributeRoleRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Sub           string                 `protobuf:"bytes,1,opt,name=sub,proto3" json:"sub,omitempty"`
	Role          string                 `protobuf:"bytes,2,opt,name=role,proto3" json:"role,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DistributeRoleRequest) Reset() {
	*x = DistributeRoleRequest{}
	mi := &file_route_permission_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DistributeRoleRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DistributeRoleRequest) ProtoMessage() {}

func (x *DistributeRoleRequest) ProtoReflect() protoreflect.Message {
	mi := &file_route_permission_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DistributeRoleRequest) Descriptor() ([]byte, []int) {
	return file_route_permission_proto_rawDescGZIP(), []int{1}
}

func (x *DistributeRoleRequest) GetSub() string {
	if x != nil {
		return x.Sub
	}
	return ""
}

func (x *DistributeRoleRequest) GetRole() string {
	if x != nil {
		return x.Role
	}
	return ""
}

type RoutePerMissionResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
	Msg           string                 `protobuf:"bytes,2,opt,name=msg,proto3" json:"msg,omitempty"`
	Result        string                 `protobuf:"bytes,3,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RoutePerMissionResponse) Reset() {
	*x = RoutePerMissionResponse{}
	mi := &file_route_permission_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RoutePerMissionResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RoutePerMissionResponse) ProtoMessage() {}

func (x *RoutePerMissionResponse) ProtoReflect() protoreflect.Message {
	mi := &file_route_permission_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RoutePerMissionResponse) Descriptor() ([]byte, []int) {
	return file_route_permission_proto_rawDescGZIP(), []int{2}
}

func (x *RoutePerMissionResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *RoutePerMissionResponse) GetMsg() string {
	if x != nil {
		return x.Msg
	}
	return ""
}

func (x *RoutePerMissionResponse) GetResult() string {
	if x != nil {
		return x.Result
	}
	return ""
}

type EnforceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          int32                  `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
	Msg           string                 `protobuf:"bytes,2,opt,name=msg,proto3" json:"msg,omitempty"`
	Result        string                 `protobuf:"bytes,3,opt,name=result,proto3" json:"result,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *EnforceResponse) Reset() {
	*x = EnforceResponse{}
	mi := &file_route_permission_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *EnforceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*EnforceResponse) ProtoMessage() {}

func (x *EnforceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_route_permission_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*EnforceResponse) Descriptor() ([]byte, []int) {
	return file_route_permission_proto_rawDescGZIP(), []int{3}
}

func (x *EnforceResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

func (x *EnforceResponse) GetMsg() string {
	if x != nil {
		return x.Msg
	}
	return ""
}

func (x *EnforceResponse) GetResult() string {
	if x != nil {
		return x.Result
	}
	return ""
}

var File_route_permission_proto protoreflect.FileDescriptor

const file_route_permission_proto_rawDesc = "" +
	"\n" +
	"\x16route_permission.proto\x12\x02pb\"`\n" +
	"\x0eEnforceRequest\x12\x10\n" +
	"\x03sub\x18\x01 \x01(\tR\x03sub\x12\x10\n" +
	"\x03obj\x18\x02 \x01(\tR\x03obj\x12\x10\n" +
	"\x03act\x18\x03 \x01(\tR\x03act\x12\x18\n" +
	"\asubType\x18\x04 \x01(\tR\asubType\"=\n" +
	"\x15DistributeRoleRequest\x12\x10\n" +
	"\x03sub\x18\x01 \x01(\tR\x03sub\x12\x12\n" +
	"\x04role\x18\x02 \x01(\tR\x04role\"W\n" +
	"\x17RoutePerMissionResponse\x12\x12\n" +
	"\x04code\x18\x01 \x01(\x05R\x04code\x12\x10\n" +
	"\x03msg\x18\x02 \x01(\tR\x03msg\x12\x16\n" +
	"\x06result\x18\x03 \x01(\tR\x06result\"O\n" +
	"\x0fEnforceResponse\x12\x12\n" +
	"\x04code\x18\x01 \x01(\x05R\x04code\x12\x10\n" +
	"\x03msg\x18\x02 \x01(\tR\x03msg\x12\x16\n" +
	"\x06result\x18\x03 \x01(\tR\x06result2\x8f\x01\n" +
	"\x0fRoutePermission\x122\n" +
	"\aEnforce\x12\x12.pb.EnforceRequest\x1a\x13.pb.EnforceResponse\x12H\n" +
	"\x0eDistributeRole\x12\x19.pb.DistributeRoleRequest\x1a\x1b.pb.RoutePerMissionResponseB\x06Z\x04.;pbb\x06proto3"

var (
	file_route_permission_proto_rawDescOnce sync.Once
	file_route_permission_proto_rawDescData []byte
)

func file_route_permission_proto_rawDescGZIP() []byte {
	file_route_permission_proto_rawDescOnce.Do(func() {
		file_route_permission_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_route_permission_proto_rawDesc), len(file_route_permission_proto_rawDesc)))
	})
	return file_route_permission_proto_rawDescData
}

var file_route_permission_proto_msgTypes = make([]protoimpl.MessageInfo, 4)
var file_route_permission_proto_goTypes = []any{
	(*EnforceRequest)(nil),
	(*DistributeRoleRequest)(nil),
	(*RoutePerMissionResponse)(nil),
	(*EnforceResponse)(nil),
}
var file_route_permission_proto_depIdxs = []int32{
	0,
	1,
	3,
	2,
	2,
	0,
	0,
	0,
	0,
}

func init() { file_route_permission_proto_init() }
func file_route_permission_proto_init() {
	if File_route_permission_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_route_permission_proto_rawDesc), len(file_route_permission_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   4,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_route_permission_proto_goTypes,
		DependencyIndexes: file_route_permission_proto_depIdxs,
		MessageInfos:      file_route_permission_proto_msgTypes,
	}.Build()
	File_route_permission_proto = out.File
	file_route_permission_proto_goTypes = nil
	file_route_permission_proto_depIdxs = nil
}
