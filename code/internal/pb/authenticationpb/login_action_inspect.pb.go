package authenticationpb

import (
	reflect "reflect"
	sync "sync"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type SmsCaptchaInspectRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Phone  string `protobuf:"bytes,1,opt,name=phone,proto3" json:"phone,omitempty"`
	Action string `protobuf:"bytes,2,opt,name=action,proto3" json:"action,omitempty"`
}

func (x *SmsCaptchaInspectRequest) Reset() {
	*x = SmsCaptchaInspectRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_login_action_inspect_proto_msgTypes[0]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *SmsCaptchaInspectRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SmsCaptchaInspectRequest) ProtoMessage() {}

func (x *SmsCaptchaInspectRequest) ProtoReflect() protoreflect.Message {
	mi := &file_login_action_inspect_proto_msgTypes[0]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SmsCaptchaInspectRequest) Descriptor() ([]byte, []int) {
	return file_login_action_inspect_proto_rawDescGZIP(), []int{0}
}

func (x *SmsCaptchaInspectRequest) GetPhone() string {
	if x != nil {
		return x.Phone
	}
	return ""
}

func (x *SmsCaptchaInspectRequest) GetAction() string {
	if x != nil {
		return x.Action
	}
	return ""
}

type EmailCaptchaInspectRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Email  string `protobuf:"bytes,1,opt,name=email,proto3" json:"email,omitempty"`
	Action string `protobuf:"bytes,2,opt,name=action,proto3" json:"action,omitempty"`
}

func (x *EmailCaptchaInspectRequest) Reset() {
	*x = EmailCaptchaInspectRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_login_action_inspect_proto_msgTypes[1]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *EmailCaptchaInspectRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*EmailCaptchaInspectRequest) ProtoMessage() {}

func (x *EmailCaptchaInspectRequest) ProtoReflect() protoreflect.Message {
	mi := &file_login_action_inspect_proto_msgTypes[1]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*EmailCaptchaInspectRequest) Descriptor() ([]byte, []int) {
	return file_login_action_inspect_proto_rawDescGZIP(), []int{1}
}

func (x *EmailCaptchaInspectRequest) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}

func (x *EmailCaptchaInspectRequest) GetAction() string {
	if x != nil {
		return x.Action
	}
	return ""
}

type LoginActionInspectResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Code int32 `protobuf:"varint,1,opt,name=code,proto3" json:"code,omitempty"`
}

func (x *LoginActionInspectResponse) Reset() {
	*x = LoginActionInspectResponse{}
	if protoimpl.UnsafeEnabled {
		mi := &file_login_action_inspect_proto_msgTypes[2]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *LoginActionInspectResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LoginActionInspectResponse) ProtoMessage() {}

func (x *LoginActionInspectResponse) ProtoReflect() protoreflect.Message {
	mi := &file_login_action_inspect_proto_msgTypes[2]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LoginActionInspectResponse) Descriptor() ([]byte, []int) {
	return file_login_action_inspect_proto_rawDescGZIP(), []int{2}
}

func (x *LoginActionInspectResponse) GetCode() int32 {
	if x != nil {
		return x.Code
	}
	return 0
}

var File_login_action_inspect_proto protoreflect.FileDescriptor

var file_login_action_inspect_proto_rawDesc = []byte{
	0x0a, 0x1a, 0x6c, 0x6f, 0x67, 0x69, 0x6e, 0x5f, 0x61, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x5f, 0x69,
	0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x2e, 0x70, 0x72, 0x6f, 0x74, 0x6f, 0x12, 0x02, 0x70, 0x62,
	0x22, 0x48, 0x0a, 0x18, 0x53, 0x6d, 0x73, 0x43, 0x61, 0x70, 0x74, 0x63, 0x68, 0x61, 0x49, 0x6e,
	0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x12, 0x14, 0x0a, 0x05,
	0x70, 0x68, 0x6f, 0x6e, 0x65, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x05, 0x70, 0x68, 0x6f,
	0x6e, 0x65, 0x12, 0x16, 0x0a, 0x06, 0x61, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x18, 0x02, 0x20, 0x01,
	0x28, 0x09, 0x52, 0x06, 0x61, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x22, 0x4a, 0x0a, 0x1a, 0x45, 0x6d,
	0x61, 0x69, 0x6c, 0x43, 0x61, 0x70, 0x74, 0x63, 0x68, 0x61, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63,
	0x74, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x12, 0x14, 0x0a, 0x05, 0x65, 0x6d, 0x61, 0x69,
	0x6c, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x05, 0x65, 0x6d, 0x61, 0x69, 0x6c, 0x12, 0x16,
	0x0a, 0x06, 0x61, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x18, 0x02, 0x20, 0x01, 0x28, 0x09, 0x52, 0x06,
	0x61, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x22, 0x30, 0x0a, 0x1a, 0x4c, 0x6f, 0x67, 0x69, 0x6e, 0x41,
	0x63, 0x74, 0x69, 0x6f, 0x6e, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x73, 0x70,
	0x6f, 0x6e, 0x73, 0x65, 0x12, 0x12, 0x0a, 0x04, 0x63, 0x6f, 0x64, 0x65, 0x18, 0x01, 0x20, 0x01,
	0x28, 0x05, 0x52, 0x04, 0x63, 0x6f, 0x64, 0x65, 0x32, 0xb6, 0x01, 0x0a, 0x12, 0x4c, 0x6f, 0x67,
	0x69, 0x6e, 0x41, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x12,
	0x4d, 0x0a, 0x0d, 0x53, 0x6d, 0x73, 0x50, 0x77, 0x64, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74,
	0x12, 0x1c, 0x2e, 0x70, 0x62, 0x2e, 0x53, 0x6d, 0x73, 0x43, 0x61, 0x70, 0x74, 0x63, 0x68, 0x61,
	0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73, 0x74, 0x1a, 0x1e,
	0x2e, 0x70, 0x62, 0x2e, 0x4c, 0x6f, 0x67, 0x69, 0x6e, 0x41, 0x63, 0x74, 0x69, 0x6f, 0x6e, 0x49,
	0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x73, 0x70, 0x6f, 0x6e, 0x73, 0x65, 0x12, 0x51,
	0x0a, 0x0f, 0x45, 0x6d, 0x61, 0x69, 0x6c, 0x50, 0x77, 0x64, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63,
	0x74, 0x12, 0x1e, 0x2e, 0x70, 0x62, 0x2e, 0x45, 0x6d, 0x61, 0x69, 0x6c, 0x43, 0x61, 0x70, 0x74,
	0x63, 0x68, 0x61, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x71, 0x75, 0x65, 0x73,
	0x74, 0x1a, 0x1e, 0x2e, 0x70, 0x62, 0x2e, 0x4c, 0x6f, 0x67, 0x69, 0x6e, 0x41, 0x63, 0x74, 0x69,
	0x6f, 0x6e, 0x49, 0x6e, 0x73, 0x70, 0x65, 0x63, 0x74, 0x52, 0x65, 0x73, 0x70, 0x6f, 0x6e, 0x73,
	0x65, 0x42, 0x06, 0x5a, 0x04, 0x2e, 0x3b, 0x70, 0x62, 0x62, 0x06, 0x70, 0x72, 0x6f, 0x74, 0x6f,
	0x33,
}

var (
	file_login_action_inspect_proto_rawDescOnce sync.Once
	file_login_action_inspect_proto_rawDescData = file_login_action_inspect_proto_rawDesc
)

func file_login_action_inspect_proto_rawDescGZIP() []byte {
	file_login_action_inspect_proto_rawDescOnce.Do(func() {
		file_login_action_inspect_proto_rawDescData = protoimpl.X.CompressGZIP(file_login_action_inspect_proto_rawDescData)
	})
	return file_login_action_inspect_proto_rawDescData
}

var file_login_action_inspect_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_login_action_inspect_proto_goTypes = []interface{}{
	(*SmsCaptchaInspectRequest)(nil),
	(*EmailCaptchaInspectRequest)(nil),
	(*LoginActionInspectResponse)(nil),
}
var file_login_action_inspect_proto_depIdxs = []int32{
	0,
	1,
	2,
	2,
	2,
	0,
	0,
	0,
	0,
}

func init() { file_login_action_inspect_proto_init() }
func file_login_action_inspect_proto_init() {
	if File_login_action_inspect_proto != nil {
		return
	}
	if !protoimpl.UnsafeEnabled {
		file_login_action_inspect_proto_msgTypes[0].Exporter = func(v interface{}, i int) interface{} {
			switch v := v.(*SmsCaptchaInspectRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_login_action_inspect_proto_msgTypes[1].Exporter = func(v interface{}, i int) interface{} {
			switch v := v.(*EmailCaptchaInspectRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_login_action_inspect_proto_msgTypes[2].Exporter = func(v interface{}, i int) interface{} {
			switch v := v.(*LoginActionInspectResponse); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: file_login_action_inspect_proto_rawDesc,
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_login_action_inspect_proto_goTypes,
		DependencyIndexes: file_login_action_inspect_proto_depIdxs,
		MessageInfos:      file_login_action_inspect_proto_msgTypes,
	}.Build()
	File_login_action_inspect_proto = out.File
	file_login_action_inspect_proto_rawDesc = nil
	file_login_action_inspect_proto_goTypes = nil
	file_login_action_inspect_proto_depIdxs = nil
}
