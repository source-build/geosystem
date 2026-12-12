package systempb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	JobConfigService_GetServiceJobs_FullMethodName = "/pb.JobConfigService/getServiceJobs"
)

type JobConfigServiceClient interface {
	GetServiceJobs(ctx context.Context, in *GetServiceJobsRequest, opts ...grpc.CallOption) (*GetServiceJobsResponse, error)
}

type jobConfigServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewJobConfigServiceClient(cc grpc.ClientConnInterface) JobConfigServiceClient {
	return &jobConfigServiceClient{cc}
}

func (c *jobConfigServiceClient) GetServiceJobs(ctx context.Context, in *GetServiceJobsRequest, opts ...grpc.CallOption) (*GetServiceJobsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetServiceJobsResponse)
	err := c.cc.Invoke(ctx, JobConfigService_GetServiceJobs_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type JobConfigServiceServer interface {
	GetServiceJobs(context.Context, *GetServiceJobsRequest) (*GetServiceJobsResponse, error)
	mustEmbedUnimplementedJobConfigServiceServer()
}

type UnimplementedJobConfigServiceServer struct{}

func (UnimplementedJobConfigServiceServer) GetServiceJobs(context.Context, *GetServiceJobsRequest) (*GetServiceJobsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetServiceJobs not implemented")
}
func (UnimplementedJobConfigServiceServer) mustEmbedUnimplementedJobConfigServiceServer() {}
func (UnimplementedJobConfigServiceServer) testEmbeddedByValue()                          {}

type UnsafeJobConfigServiceServer interface {
	mustEmbedUnimplementedJobConfigServiceServer()
}

func RegisterJobConfigServiceServer(s grpc.ServiceRegistrar, srv JobConfigServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&JobConfigService_ServiceDesc, srv)
}

func _JobConfigService_GetServiceJobs_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetServiceJobsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(JobConfigServiceServer).GetServiceJobs(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: JobConfigService_GetServiceJobs_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(JobConfigServiceServer).GetServiceJobs(ctx, req.(*GetServiceJobsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var JobConfigService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.JobConfigService",
	HandlerType: (*JobConfigServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "getServiceJobs",
			Handler:    _JobConfigService_GetServiceJobs_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "job_config.proto",
}
