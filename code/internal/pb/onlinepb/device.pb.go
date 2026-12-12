package onlinepb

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

type GetIdleDeviceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetIdleDeviceRequest) Reset() {
	*x = GetIdleDeviceRequest{}
	mi := &file_service_online_proto_device_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetIdleDeviceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetIdleDeviceRequest) ProtoMessage() {}

func (x *GetIdleDeviceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetIdleDeviceRequest) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{0}
}

type GetIdleDeviceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	DeviceCode    string                 `protobuf:"bytes,1,opt,name=DeviceCode,proto3" json:"DeviceCode,omitempty"`
	Available     bool                   `protobuf:"varint,2,opt,name=Available,proto3" json:"Available,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetIdleDeviceResponse) Reset() {
	*x = GetIdleDeviceResponse{}
	mi := &file_service_online_proto_device_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetIdleDeviceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetIdleDeviceResponse) ProtoMessage() {}

func (x *GetIdleDeviceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetIdleDeviceResponse) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{1}
}

func (x *GetIdleDeviceResponse) GetDeviceCode() string {
	if x != nil {
		return x.DeviceCode
	}
	return ""
}

func (x *GetIdleDeviceResponse) GetAvailable() bool {
	if x != nil {
		return x.Available
	}
	return false
}

type SendDeviceRequestRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	DeviceCode     string                 `protobuf:"bytes,1,opt,name=DeviceCode,proto3" json:"DeviceCode,omitempty"`
	Action         string                 `protobuf:"bytes,2,opt,name=Action,proto3" json:"Action,omitempty"`
	Data           string                 `protobuf:"bytes,3,opt,name=Data,proto3" json:"Data,omitempty"`
	TimeoutSeconds int32                  `protobuf:"varint,4,opt,name=TimeoutSeconds,proto3" json:"TimeoutSeconds,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *SendDeviceRequestRequest) Reset() {
	*x = SendDeviceRequestRequest{}
	mi := &file_service_online_proto_device_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendDeviceRequestRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendDeviceRequestRequest) ProtoMessage() {}

func (x *SendDeviceRequestRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendDeviceRequestRequest) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{2}
}

func (x *SendDeviceRequestRequest) GetDeviceCode() string {
	if x != nil {
		return x.DeviceCode
	}
	return ""
}

func (x *SendDeviceRequestRequest) GetAction() string {
	if x != nil {
		return x.Action
	}
	return ""
}

func (x *SendDeviceRequestRequest) GetData() string {
	if x != nil {
		return x.Data
	}
	return ""
}

func (x *SendDeviceRequestRequest) GetTimeoutSeconds() int32 {
	if x != nil {
		return x.TimeoutSeconds
	}
	return 0
}

type SendDeviceRequestResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Data          string                 `protobuf:"bytes,1,opt,name=Data,proto3" json:"Data,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendDeviceRequestResponse) Reset() {
	*x = SendDeviceRequestResponse{}
	mi := &file_service_online_proto_device_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendDeviceRequestResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendDeviceRequestResponse) ProtoMessage() {}

func (x *SendDeviceRequestResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendDeviceRequestResponse) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{3}
}

func (x *SendDeviceRequestResponse) GetData() string {
	if x != nil {
		return x.Data
	}
	return ""
}

type NotifyDeviceRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	DeviceCode    string                 `protobuf:"bytes,1,opt,name=DeviceCode,proto3" json:"DeviceCode,omitempty"`
	Action        string                 `protobuf:"bytes,2,opt,name=Action,proto3" json:"Action,omitempty"`
	Data          string                 `protobuf:"bytes,3,opt,name=Data,proto3" json:"Data,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *NotifyDeviceRequest) Reset() {
	*x = NotifyDeviceRequest{}
	mi := &file_service_online_proto_device_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *NotifyDeviceRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*NotifyDeviceRequest) ProtoMessage() {}

func (x *NotifyDeviceRequest) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*NotifyDeviceRequest) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{4}
}

func (x *NotifyDeviceRequest) GetDeviceCode() string {
	if x != nil {
		return x.DeviceCode
	}
	return ""
}

func (x *NotifyDeviceRequest) GetAction() string {
	if x != nil {
		return x.Action
	}
	return ""
}

func (x *NotifyDeviceRequest) GetData() string {
	if x != nil {
		return x.Data
	}
	return ""
}

type NotifyDeviceResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Success       bool                   `protobuf:"varint,1,opt,name=Success,proto3" json:"Success,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *NotifyDeviceResponse) Reset() {
	*x = NotifyDeviceResponse{}
	mi := &file_service_online_proto_device_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *NotifyDeviceResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*NotifyDeviceResponse) ProtoMessage() {}

func (x *NotifyDeviceResponse) ProtoReflect() protoreflect.Message {
	mi := &file_service_online_proto_device_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*NotifyDeviceResponse) Descriptor() ([]byte, []int) {
	return file_service_online_proto_device_proto_rawDescGZIP(), []int{5}
}

func (x *NotifyDeviceResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

var File_service_online_proto_device_proto protoreflect.FileDescriptor

const file_service_online_proto_device_proto_rawDesc = "" +
	"\n" +
	"!service/online/proto/device.proto\x12\x02pb\"\x16\n" +
	"\x14GetIdleDeviceRequest\"U\n" +
	"\x15GetIdleDeviceResponse\x12\x1e\n" +
	"\n" +
	"DeviceCode\x18\x01 \x01(\tR\n" +
	"DeviceCode\x12\x1c\n" +
	"\tAvailable\x18\x02 \x01(\bR\tAvailable\"\x8e\x01\n" +
	"\x18SendDeviceRequestRequest\x12\x1e\n" +
	"\n" +
	"DeviceCode\x18\x01 \x01(\tR\n" +
	"DeviceCode\x12\x16\n" +
	"\x06Action\x18\x02 \x01(\tR\x06Action\x12\x12\n" +
	"\x04Data\x18\x03 \x01(\tR\x04Data\x12&\n" +
	"\x0eTimeoutSeconds\x18\x04 \x01(\x05R\x0eTimeoutSeconds\"/\n" +
	"\x19SendDeviceRequestResponse\x12\x12\n" +
	"\x04Data\x18\x01 \x01(\tR\x04Data\"a\n" +
	"\x13NotifyDeviceRequest\x12\x1e\n" +
	"\n" +
	"DeviceCode\x18\x01 \x01(\tR\n" +
	"DeviceCode\x12\x16\n" +
	"\x06Action\x18\x02 \x01(\tR\x06Action\x12\x12\n" +
	"\x04Data\x18\x03 \x01(\tR\x04Data\"0\n" +
	"\x14NotifyDeviceResponse\x12\x18\n" +
	"\aSuccess\x18\x01 \x01(\bR\aSuccess2\xe3\x01\n" +
	"\x06Device\x12D\n" +
	"\rGetIdleDevice\x12\x18.pb.GetIdleDeviceRequest\x1a\x19.pb.GetIdleDeviceResponse\x12P\n" +
	"\x11SendDeviceRequest\x12\x1c.pb.SendDeviceRequestRequest\x1a\x1d.pb.SendDeviceRequestResponse\x12A\n" +
	"\fNotifyDevice\x12\x17.pb.NotifyDeviceRequest\x1a\x18.pb.NotifyDeviceResponseB\fZ\n" +
	".;onlinepbb\x06proto3"

var (
	file_service_online_proto_device_proto_rawDescOnce sync.Once
	file_service_online_proto_device_proto_rawDescData []byte
)

func file_service_online_proto_device_proto_rawDescGZIP() []byte {
	file_service_online_proto_device_proto_rawDescOnce.Do(func() {
		file_service_online_proto_device_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_service_online_proto_device_proto_rawDesc), len(file_service_online_proto_device_proto_rawDesc)))
	})
	return file_service_online_proto_device_proto_rawDescData
}

var file_service_online_proto_device_proto_msgTypes = make([]protoimpl.MessageInfo, 6)
var file_service_online_proto_device_proto_goTypes = []any{
	(*GetIdleDeviceRequest)(nil),
	(*GetIdleDeviceResponse)(nil),
	(*SendDeviceRequestRequest)(nil),
	(*SendDeviceRequestResponse)(nil),
	(*NotifyDeviceRequest)(nil),
	(*NotifyDeviceResponse)(nil),
}
var file_service_online_proto_device_proto_depIdxs = []int32{
	0,
	2,
	4,
	1,
	3,
	5,
	3,
	0,
	0,
	0,
	0,
}

func init() { file_service_online_proto_device_proto_init() }
func file_service_online_proto_device_proto_init() {
	if File_service_online_proto_device_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_service_online_proto_device_proto_rawDesc), len(file_service_online_proto_device_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   6,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_service_online_proto_device_proto_goTypes,
		DependencyIndexes: file_service_online_proto_device_proto_depIdxs,
		MessageInfos:      file_service_online_proto_device_proto_msgTypes,
	}.Build()
	File_service_online_proto_device_proto = out.File
	file_service_online_proto_device_proto_goTypes = nil
	file_service_online_proto_device_proto_depIdxs = nil
}
