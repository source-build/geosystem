package geopb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	KnowledgeBase_GetKnowledgeSnapshot_FullMethodName = "/pb.KnowledgeBase/GetKnowledgeSnapshot"
)

type KnowledgeBaseClient interface {
	GetKnowledgeSnapshot(ctx context.Context, in *GetKnowledgeSnapshotRequest, opts ...grpc.CallOption) (*GetKnowledgeSnapshotResponse, error)
}

type knowledgeBaseClient struct {
	cc grpc.ClientConnInterface
}

func NewKnowledgeBaseClient(cc grpc.ClientConnInterface) KnowledgeBaseClient {
	return &knowledgeBaseClient{cc}
}

func (c *knowledgeBaseClient) GetKnowledgeSnapshot(ctx context.Context, in *GetKnowledgeSnapshotRequest, opts ...grpc.CallOption) (*GetKnowledgeSnapshotResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetKnowledgeSnapshotResponse)
	err := c.cc.Invoke(ctx, KnowledgeBase_GetKnowledgeSnapshot_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type KnowledgeBaseServer interface {
	GetKnowledgeSnapshot(context.Context, *GetKnowledgeSnapshotRequest) (*GetKnowledgeSnapshotResponse, error)
	mustEmbedUnimplementedKnowledgeBaseServer()
}

type UnimplementedKnowledgeBaseServer struct{}

func (UnimplementedKnowledgeBaseServer) GetKnowledgeSnapshot(context.Context, *GetKnowledgeSnapshotRequest) (*GetKnowledgeSnapshotResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetKnowledgeSnapshot not implemented")
}
func (UnimplementedKnowledgeBaseServer) mustEmbedUnimplementedKnowledgeBaseServer() {}
func (UnimplementedKnowledgeBaseServer) testEmbeddedByValue()                       {}

type UnsafeKnowledgeBaseServer interface {
	mustEmbedUnimplementedKnowledgeBaseServer()
}

func RegisterKnowledgeBaseServer(s grpc.ServiceRegistrar, srv KnowledgeBaseServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&KnowledgeBase_ServiceDesc, srv)
}

func _KnowledgeBase_GetKnowledgeSnapshot_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetKnowledgeSnapshotRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(KnowledgeBaseServer).GetKnowledgeSnapshot(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: KnowledgeBase_GetKnowledgeSnapshot_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(KnowledgeBaseServer).GetKnowledgeSnapshot(ctx, req.(*GetKnowledgeSnapshotRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var KnowledgeBase_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.KnowledgeBase",
	HandlerType: (*KnowledgeBaseServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetKnowledgeSnapshot",
			Handler:    _KnowledgeBase_GetKnowledgeSnapshot_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "knowledge_base.proto",
}
