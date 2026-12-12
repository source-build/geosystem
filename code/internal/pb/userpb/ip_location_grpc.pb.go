package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	IpLocation_GetIpLocation_FullMethodName = "/pb.IpLocation/GetIpLocation"
)

type IpLocationClient interface {
	GetIpLocation(ctx context.Context, in *GetIpLocationRequest, opts ...grpc.CallOption) (*GetIpLocationResponse, error)
}

type ipLocationClient struct {
	cc grpc.ClientConnInterface
}

func NewIpLocationClient(cc grpc.ClientConnInterface) IpLocationClient {
	return &ipLocationClient{cc}
}

func (c *ipLocationClient) GetIpLocation(ctx context.Context, in *GetIpLocationRequest, opts ...grpc.CallOption) (*GetIpLocationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetIpLocationResponse)
	err := c.cc.Invoke(ctx, IpLocation_GetIpLocation_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type IpLocationServer interface {
	GetIpLocation(context.Context, *GetIpLocationRequest) (*GetIpLocationResponse, error)
	mustEmbedUnimplementedIpLocationServer()
}

type UnimplementedIpLocationServer struct{}

func (UnimplementedIpLocationServer) GetIpLocation(context.Context, *GetIpLocationRequest) (*GetIpLocationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetIpLocation not implemented")
}
func (UnimplementedIpLocationServer) mustEmbedUnimplementedIpLocationServer() {}
func (UnimplementedIpLocationServer) testEmbeddedByValue()                    {}

type UnsafeIpLocationServer interface {
	mustEmbedUnimplementedIpLocationServer()
}

func RegisterIpLocationServer(s grpc.ServiceRegistrar, srv IpLocationServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&IpLocation_ServiceDesc, srv)
}

func _IpLocation_GetIpLocation_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetIpLocationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(IpLocationServer).GetIpLocation(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: IpLocation_GetIpLocation_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(IpLocationServer).GetIpLocation(ctx, req.(*GetIpLocationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var IpLocation_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.IpLocation",
	HandlerType: (*IpLocationServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetIpLocation",
			Handler:    _IpLocation_GetIpLocation_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "ip_location.proto",
}
