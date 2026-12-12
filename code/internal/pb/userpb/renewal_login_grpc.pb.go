package userpb

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	RenewalLogin_ReissueToken_FullMethodName = "/pb.RenewalLogin/ReissueToken"
)

type RenewalLoginClient interface {
	ReissueToken(ctx context.Context, in *ReissueTokenRequest, opts ...grpc.CallOption) (*ReissueTokenResponse, error)
}

type renewalLoginClient struct {
	cc grpc.ClientConnInterface
}

func NewRenewalLoginClient(cc grpc.ClientConnInterface) RenewalLoginClient {
	return &renewalLoginClient{cc}
}

func (c *renewalLoginClient) ReissueToken(ctx context.Context, in *ReissueTokenRequest, opts ...grpc.CallOption) (*ReissueTokenResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ReissueTokenResponse)
	err := c.cc.Invoke(ctx, RenewalLogin_ReissueToken_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type RenewalLoginServer interface {
	ReissueToken(context.Context, *ReissueTokenRequest) (*ReissueTokenResponse, error)
	mustEmbedUnimplementedRenewalLoginServer()
}

type UnimplementedRenewalLoginServer struct{}

func (UnimplementedRenewalLoginServer) ReissueToken(context.Context, *ReissueTokenRequest) (*ReissueTokenResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReissueToken not implemented")
}
func (UnimplementedRenewalLoginServer) mustEmbedUnimplementedRenewalLoginServer() {}
func (UnimplementedRenewalLoginServer) testEmbeddedByValue()                      {}

type UnsafeRenewalLoginServer interface {
	mustEmbedUnimplementedRenewalLoginServer()
}

func RegisterRenewalLoginServer(s grpc.ServiceRegistrar, srv RenewalLoginServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&RenewalLogin_ServiceDesc, srv)
}

func _RenewalLogin_ReissueToken_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReissueTokenRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(RenewalLoginServer).ReissueToken(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: RenewalLogin_ReissueToken_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RenewalLoginServer).ReissueToken(ctx, req.(*ReissueTokenRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var RenewalLogin_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.RenewalLogin",
	HandlerType: (*RenewalLoginServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ReissueToken",
			Handler:    _RenewalLogin_ReissueToken_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "renewal_login.proto",
}
