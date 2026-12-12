package onlinepb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	Sse_GetUserOnlineInfo_FullMethodName = "/pb.Sse/GetUserOnlineInfo"
)

type SseClient interface {
	GetUserOnlineInfo(ctx context.Context, in *GetUserOnlineInfoRequest, opts ...grpc.CallOption) (*GetUserOnlineInfoResponse, error)
}

type sseClient struct {
	cc grpc.ClientConnInterface
}

func NewSseClient(cc grpc.ClientConnInterface) SseClient {
	return &sseClient{cc}
}

func (c *sseClient) GetUserOnlineInfo(ctx context.Context, in *GetUserOnlineInfoRequest, opts ...grpc.CallOption) (*GetUserOnlineInfoResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUserOnlineInfoResponse)
	err := c.cc.Invoke(ctx, Sse_GetUserOnlineInfo_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type SseServer interface {
	GetUserOnlineInfo(context.Context, *GetUserOnlineInfoRequest) (*GetUserOnlineInfoResponse, error)
	mustEmbedUnimplementedSseServer()
}

type UnimplementedSseServer struct{}

func (UnimplementedSseServer) GetUserOnlineInfo(context.Context, *GetUserOnlineInfoRequest) (*GetUserOnlineInfoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUserOnlineInfo not implemented")
}
func (UnimplementedSseServer) mustEmbedUnimplementedSseServer() {}
func (UnimplementedSseServer) testEmbeddedByValue()             {}

type UnsafeSseServer interface {
	mustEmbedUnimplementedSseServer()
}

func RegisterSseServer(s grpc.ServiceRegistrar, srv SseServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&Sse_ServiceDesc, srv)
}

func _Sse_GetUserOnlineInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserOnlineInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SseServer).GetUserOnlineInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Sse_GetUserOnlineInfo_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SseServer).GetUserOnlineInfo(ctx, req.(*GetUserOnlineInfoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var Sse_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.Sse",
	HandlerType: (*SseServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetUserOnlineInfo",
			Handler:    _Sse_GetUserOnlineInfo_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "sse.proto",
}
