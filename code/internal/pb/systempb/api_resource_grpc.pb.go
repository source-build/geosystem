package systempb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

const _ = grpc.SupportPackageIsVersion9

const (
	ApiResource_ReportApiRoutes_FullMethodName = "/pb.ApiResource/reportApiRoutes"
	ApiResource_GetApiRoutes_FullMethodName    = "/pb.ApiResource/getApiRoutes"
)

type ApiResourceClient interface {
	ReportApiRoutes(ctx context.Context, in *ReportApiRoutesRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	GetApiRoutes(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*GetApiRoutesResponse, error)
}

type apiResourceClient struct {
	cc grpc.ClientConnInterface
}

func NewApiResourceClient(cc grpc.ClientConnInterface) ApiResourceClient {
	return &apiResourceClient{cc}
}

func (c *apiResourceClient) ReportApiRoutes(ctx context.Context, in *ReportApiRoutesRequest, opts ...grpc.CallOption) (*emptypb.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(emptypb.Empty)
	err := c.cc.Invoke(ctx, ApiResource_ReportApiRoutes_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *apiResourceClient) GetApiRoutes(ctx context.Context, in *emptypb.Empty, opts ...grpc.CallOption) (*GetApiRoutesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetApiRoutesResponse)
	err := c.cc.Invoke(ctx, ApiResource_GetApiRoutes_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type ApiResourceServer interface {
	ReportApiRoutes(context.Context, *ReportApiRoutesRequest) (*emptypb.Empty, error)
	GetApiRoutes(context.Context, *emptypb.Empty) (*GetApiRoutesResponse, error)
	mustEmbedUnimplementedApiResourceServer()
}

type UnimplementedApiResourceServer struct{}

func (UnimplementedApiResourceServer) ReportApiRoutes(context.Context, *ReportApiRoutesRequest) (*emptypb.Empty, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReportApiRoutes not implemented")
}
func (UnimplementedApiResourceServer) GetApiRoutes(context.Context, *emptypb.Empty) (*GetApiRoutesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetApiRoutes not implemented")
}
func (UnimplementedApiResourceServer) mustEmbedUnimplementedApiResourceServer() {}
func (UnimplementedApiResourceServer) testEmbeddedByValue()                     {}

type UnsafeApiResourceServer interface {
	mustEmbedUnimplementedApiResourceServer()
}

func RegisterApiResourceServer(s grpc.ServiceRegistrar, srv ApiResourceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&ApiResource_ServiceDesc, srv)
}

func _ApiResource_ReportApiRoutes_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReportApiRoutesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApiResourceServer).ReportApiRoutes(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApiResource_ReportApiRoutes_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApiResourceServer).ReportApiRoutes(ctx, req.(*ReportApiRoutesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApiResource_GetApiRoutes_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(emptypb.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApiResourceServer).GetApiRoutes(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApiResource_GetApiRoutes_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApiResourceServer).GetApiRoutes(ctx, req.(*emptypb.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

var ApiResource_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.ApiResource",
	HandlerType: (*ApiResourceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "reportApiRoutes",
			Handler:    _ApiResource_ReportApiRoutes_Handler,
		},
		{
			MethodName: "getApiRoutes",
			Handler:    _ApiResource_GetApiRoutes_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "api_resource.proto",
}
