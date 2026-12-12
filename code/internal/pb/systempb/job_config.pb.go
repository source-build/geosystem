package systempb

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

type JobConfig struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint64                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	JobCode       string                 `protobuf:"bytes,2,opt,name=job_code,json=jobCode,proto3" json:"job_code,omitempty"`
	JobName       string                 `protobuf:"bytes,3,opt,name=job_name,json=jobName,proto3" json:"job_name,omitempty"`
	CronSpec      string                 `protobuf:"bytes,4,opt,name=cron_spec,json=cronSpec,proto3" json:"cron_spec,omitempty"`
	Enabled       bool                   `protobuf:"varint,5,opt,name=enabled,proto3" json:"enabled,omitempty"`
	Version       uint64                 `protobuf:"varint,6,opt,name=version,proto3" json:"version,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *JobConfig) Reset() {
	*x = JobConfig{}
	mi := &file_job_config_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *JobConfig) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*JobConfig) ProtoMessage() {}

func (x *JobConfig) ProtoReflect() protoreflect.Message {
	mi := &file_job_config_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*JobConfig) Descriptor() ([]byte, []int) {
	return file_job_config_proto_rawDescGZIP(), []int{0}
}

func (x *JobConfig) GetId() uint64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *JobConfig) GetJobCode() string {
	if x != nil {
		return x.JobCode
	}
	return ""
}

func (x *JobConfig) GetJobName() string {
	if x != nil {
		return x.JobName
	}
	return ""
}

func (x *JobConfig) GetCronSpec() string {
	if x != nil {
		return x.CronSpec
	}
	return ""
}

func (x *JobConfig) GetEnabled() bool {
	if x != nil {
		return x.Enabled
	}
	return false
}

func (x *JobConfig) GetVersion() uint64 {
	if x != nil {
		return x.Version
	}
	return 0
}

type GetServiceJobsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ServiceCode   string                 `protobuf:"bytes,1,opt,name=service_code,json=serviceCode,proto3" json:"service_code,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetServiceJobsRequest) Reset() {
	*x = GetServiceJobsRequest{}
	mi := &file_job_config_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetServiceJobsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetServiceJobsRequest) ProtoMessage() {}

func (x *GetServiceJobsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_job_config_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetServiceJobsRequest) Descriptor() ([]byte, []int) {
	return file_job_config_proto_rawDescGZIP(), []int{1}
}

func (x *GetServiceJobsRequest) GetServiceCode() string {
	if x != nil {
		return x.ServiceCode
	}
	return ""
}

type GetServiceJobsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Revision      int64                  `protobuf:"varint,1,opt,name=revision,proto3" json:"revision,omitempty"`
	Tasks         []*JobConfig           `protobuf:"bytes,2,rep,name=tasks,proto3" json:"tasks,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetServiceJobsResponse) Reset() {
	*x = GetServiceJobsResponse{}
	mi := &file_job_config_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetServiceJobsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetServiceJobsResponse) ProtoMessage() {}

func (x *GetServiceJobsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_job_config_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetServiceJobsResponse) Descriptor() ([]byte, []int) {
	return file_job_config_proto_rawDescGZIP(), []int{2}
}

func (x *GetServiceJobsResponse) GetRevision() int64 {
	if x != nil {
		return x.Revision
	}
	return 0
}

func (x *GetServiceJobsResponse) GetTasks() []*JobConfig {
	if x != nil {
		return x.Tasks
	}
	return nil
}

var File_job_config_proto protoreflect.FileDescriptor

const file_job_config_proto_rawDesc = "" +
	"\n" +
	"\x10job_config.proto\x12\x02pb\"\xa2\x01\n" +
	"\tJobConfig\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x04R\x02id\x12\x19\n" +
	"\bjob_code\x18\x02 \x01(\tR\ajobCode\x12\x19\n" +
	"\bjob_name\x18\x03 \x01(\tR\ajobName\x12\x1b\n" +
	"\tcron_spec\x18\x04 \x01(\tR\bcronSpec\x12\x18\n" +
	"\aenabled\x18\x05 \x01(\bR\aenabled\x12\x18\n" +
	"\aversion\x18\x06 \x01(\x04R\aversion\":\n" +
	"\x15GetServiceJobsRequest\x12!\n" +
	"\fservice_code\x18\x01 \x01(\tR\vserviceCode\"Y\n" +
	"\x16GetServiceJobsResponse\x12\x1a\n" +
	"\brevision\x18\x01 \x01(\x03R\brevision\x12#\n" +
	"\x05tasks\x18\x02 \x03(\v2\r.pb.JobConfigR\x05tasks2[\n" +
	"\x10JobConfigService\x12G\n" +
	"\x0egetServiceJobs\x12\x19.pb.GetServiceJobsRequest\x1a\x1a.pb.GetServiceJobsResponseB\fZ\n" +
	".;systempbb\x06proto3"

var (
	file_job_config_proto_rawDescOnce sync.Once
	file_job_config_proto_rawDescData []byte
)

func file_job_config_proto_rawDescGZIP() []byte {
	file_job_config_proto_rawDescOnce.Do(func() {
		file_job_config_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_job_config_proto_rawDesc), len(file_job_config_proto_rawDesc)))
	})
	return file_job_config_proto_rawDescData
}

var file_job_config_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_job_config_proto_goTypes = []any{
	(*JobConfig)(nil),
	(*GetServiceJobsRequest)(nil),
	(*GetServiceJobsResponse)(nil),
}
var file_job_config_proto_depIdxs = []int32{
	0,
	1,
	2,
	2,
	1,
	1,
	1,
	0,
}

func init() { file_job_config_proto_init() }
func file_job_config_proto_init() {
	if File_job_config_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_job_config_proto_rawDesc), len(file_job_config_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_job_config_proto_goTypes,
		DependencyIndexes: file_job_config_proto_depIdxs,
		MessageInfos:      file_job_config_proto_msgTypes,
	}.Build()
	File_job_config_proto = out.File
	file_job_config_proto_goTypes = nil
	file_job_config_proto_depIdxs = nil
}
