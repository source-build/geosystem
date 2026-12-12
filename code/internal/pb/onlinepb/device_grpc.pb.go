package onlinepb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	Device_GetIdleDevice_FullMethodName     = "/pb.Device/GetIdleDevice"
	Device_SendDeviceRequest_FullMethodName = "/pb.Device/SendDeviceRequest"
	Device_NotifyDevice_FullMethodName      = "/pb.Device/NotifyDevice"
)

type DeviceClient interface {
	GetIdleDevice(ctx context.Context, in *GetIdleDeviceRequest, opts ...grpc.CallOption) (*GetIdleDeviceResponse, error)
	SendDeviceRequest(ctx context.Context, in *SendDeviceRequestRequest, opts ...grpc.CallOption) (*SendDeviceRequestResponse, error)
	NotifyDevice(ctx context.Context, in *NotifyDeviceRequest, opts ...grpc.CallOption) (*NotifyDeviceResponse, error)
}

type deviceClient struct {
	cc grpc.ClientConnInterface
}

func NewDeviceClient(cc grpc.ClientConnInterface) DeviceClient {
	return &deviceClient{cc}
}

func (c *deviceClient) GetIdleDevice(ctx context.Context, in *GetIdleDeviceRequest, opts ...grpc.CallOption) (*GetIdleDeviceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetIdleDeviceResponse)
	err := c.cc.Invoke(ctx, Device_GetIdleDevice_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *deviceClient) SendDeviceRequest(ctx context.Context, in *SendDeviceRequestRequest, opts ...grpc.CallOption) (*SendDeviceRequestResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendDeviceRequestResponse)
	err := c.cc.Invoke(ctx, Device_SendDeviceRequest_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *deviceClient) NotifyDevice(ctx context.Context, in *NotifyDeviceRequest, opts ...grpc.CallOption) (*NotifyDeviceResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(NotifyDeviceResponse)
	err := c.cc.Invoke(ctx, Device_NotifyDevice_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type DeviceServer interface {
	GetIdleDevice(context.Context, *GetIdleDeviceRequest) (*GetIdleDeviceResponse, error)
	SendDeviceRequest(context.Context, *SendDeviceRequestRequest) (*SendDeviceRequestResponse, error)
	NotifyDevice(context.Context, *NotifyDeviceRequest) (*NotifyDeviceResponse, error)
	mustEmbedUnimplementedDeviceServer()
}

type UnimplementedDeviceServer struct{}

func (UnimplementedDeviceServer) GetIdleDevice(context.Context, *GetIdleDeviceRequest) (*GetIdleDeviceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetIdleDevice not implemented")
}
func (UnimplementedDeviceServer) SendDeviceRequest(context.Context, *SendDeviceRequestRequest) (*SendDeviceRequestResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SendDeviceRequest not implemented")
}
func (UnimplementedDeviceServer) NotifyDevice(context.Context, *NotifyDeviceRequest) (*NotifyDeviceResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method NotifyDevice not implemented")
}
func (UnimplementedDeviceServer) mustEmbedUnimplementedDeviceServer() {}
func (UnimplementedDeviceServer) testEmbeddedByValue()                {}

type UnsafeDeviceServer interface {
	mustEmbedUnimplementedDeviceServer()
}

func RegisterDeviceServer(s grpc.ServiceRegistrar, srv DeviceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&Device_ServiceDesc, srv)
}

func _Device_GetIdleDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetIdleDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DeviceServer).GetIdleDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Device_GetIdleDevice_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DeviceServer).GetIdleDevice(ctx, req.(*GetIdleDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Device_SendDeviceRequest_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendDeviceRequestRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DeviceServer).SendDeviceRequest(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Device_SendDeviceRequest_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DeviceServer).SendDeviceRequest(ctx, req.(*SendDeviceRequestRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _Device_NotifyDevice_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(NotifyDeviceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DeviceServer).NotifyDevice(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Device_NotifyDevice_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DeviceServer).NotifyDevice(ctx, req.(*NotifyDeviceRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var Device_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.Device",
	HandlerType: (*DeviceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetIdleDevice",
			Handler:    _Device_GetIdleDevice_Handler,
		},
		{
			MethodName: "SendDeviceRequest",
			Handler:    _Device_SendDeviceRequest_Handler,
		},
		{
			MethodName: "NotifyDevice",
			Handler:    _Device_NotifyDevice_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "service/online/proto/device.proto",
}
