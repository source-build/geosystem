package userpb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	CloudFolder_GetCloudImages_FullMethodName            = "/pb.CloudFolder/GetCloudImages"
	CloudFolder_GetUploadURL_FullMethodName              = "/pb.CloudFolder/GetUploadURL"
	CloudFolder_SaveCloudFile_FullMethodName             = "/pb.CloudFolder/SaveCloudFile"
	CloudFolder_GetCloudFilesByKeys_FullMethodName       = "/pb.CloudFolder/GetCloudFilesByKeys"
	CloudFolder_CheckCloudStorage_FullMethodName         = "/pb.CloudFolder/CheckCloudStorage"
	CloudFolder_DeleteCloudFiles_FullMethodName          = "/pb.CloudFolder/DeleteCloudFiles"
	CloudFolder_DeleteCloudFilesByKeys_FullMethodName    = "/pb.CloudFolder/DeleteCloudFilesByKeys"
	CloudFolder_CopyCloudFiles_FullMethodName            = "/pb.CloudFolder/CopyCloudFiles"
	CloudFolder_ChargeSiteBuildStorage_FullMethodName    = "/pb.CloudFolder/ChargeSiteBuildStorage"
	CloudFolder_ReleaseSiteBuildStorage_FullMethodName   = "/pb.CloudFolder/ReleaseSiteBuildStorage"
	CloudFolder_ChargeSiteContentStorage_FullMethodName  = "/pb.CloudFolder/ChargeSiteContentStorage"
	CloudFolder_ReleaseSiteContentStorage_FullMethodName = "/pb.CloudFolder/ReleaseSiteContentStorage"
)

type CloudFolderClient interface {
	GetCloudImages(ctx context.Context, in *GetCloudImagesRequest, opts ...grpc.CallOption) (*GetCloudImagesResponse, error)
	GetUploadURL(ctx context.Context, in *GetUploadURLRequest, opts ...grpc.CallOption) (*GetUploadURLResponse, error)
	SaveCloudFile(ctx context.Context, in *SaveCloudFileRequest, opts ...grpc.CallOption) (*SaveCloudFileResponse, error)
	GetCloudFilesByKeys(ctx context.Context, in *GetCloudFilesByKeysRequest, opts ...grpc.CallOption) (*GetCloudFilesByKeysResponse, error)
	CheckCloudStorage(ctx context.Context, in *CheckCloudStorageRequest, opts ...grpc.CallOption) (*CheckCloudStorageResponse, error)
	DeleteCloudFiles(ctx context.Context, in *DeleteCloudFilesRequest, opts ...grpc.CallOption) (*DeleteCloudFilesResponse, error)
	DeleteCloudFilesByKeys(ctx context.Context, in *DeleteCloudFilesByKeysRequest, opts ...grpc.CallOption) (*DeleteCloudFilesByKeysResponse, error)
	CopyCloudFiles(ctx context.Context, in *CopyCloudFilesRequest, opts ...grpc.CallOption) (*CopyCloudFilesResponse, error)
	ChargeSiteBuildStorage(ctx context.Context, in *ChargeSiteBuildStorageRequest, opts ...grpc.CallOption) (*ChargeSiteBuildStorageResponse, error)
	ReleaseSiteBuildStorage(ctx context.Context, in *ReleaseSiteBuildStorageRequest, opts ...grpc.CallOption) (*ReleaseSiteBuildStorageResponse, error)
	ChargeSiteContentStorage(ctx context.Context, in *ChargeSiteContentStorageRequest, opts ...grpc.CallOption) (*ChargeSiteBuildStorageResponse, error)
	ReleaseSiteContentStorage(ctx context.Context, in *ReleaseSiteBuildStorageRequest, opts ...grpc.CallOption) (*ReleaseSiteBuildStorageResponse, error)
}

type cloudFolderClient struct {
	cc grpc.ClientConnInterface
}

func NewCloudFolderClient(cc grpc.ClientConnInterface) CloudFolderClient {
	return &cloudFolderClient{cc}
}

func (c *cloudFolderClient) GetCloudImages(ctx context.Context, in *GetCloudImagesRequest, opts ...grpc.CallOption) (*GetCloudImagesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetCloudImagesResponse)
	err := c.cc.Invoke(ctx, CloudFolder_GetCloudImages_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) GetUploadURL(ctx context.Context, in *GetUploadURLRequest, opts ...grpc.CallOption) (*GetUploadURLResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetUploadURLResponse)
	err := c.cc.Invoke(ctx, CloudFolder_GetUploadURL_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) SaveCloudFile(ctx context.Context, in *SaveCloudFileRequest, opts ...grpc.CallOption) (*SaveCloudFileResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SaveCloudFileResponse)
	err := c.cc.Invoke(ctx, CloudFolder_SaveCloudFile_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) GetCloudFilesByKeys(ctx context.Context, in *GetCloudFilesByKeysRequest, opts ...grpc.CallOption) (*GetCloudFilesByKeysResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetCloudFilesByKeysResponse)
	err := c.cc.Invoke(ctx, CloudFolder_GetCloudFilesByKeys_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) CheckCloudStorage(ctx context.Context, in *CheckCloudStorageRequest, opts ...grpc.CallOption) (*CheckCloudStorageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CheckCloudStorageResponse)
	err := c.cc.Invoke(ctx, CloudFolder_CheckCloudStorage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) DeleteCloudFiles(ctx context.Context, in *DeleteCloudFilesRequest, opts ...grpc.CallOption) (*DeleteCloudFilesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DeleteCloudFilesResponse)
	err := c.cc.Invoke(ctx, CloudFolder_DeleteCloudFiles_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) DeleteCloudFilesByKeys(ctx context.Context, in *DeleteCloudFilesByKeysRequest, opts ...grpc.CallOption) (*DeleteCloudFilesByKeysResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DeleteCloudFilesByKeysResponse)
	err := c.cc.Invoke(ctx, CloudFolder_DeleteCloudFilesByKeys_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) CopyCloudFiles(ctx context.Context, in *CopyCloudFilesRequest, opts ...grpc.CallOption) (*CopyCloudFilesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CopyCloudFilesResponse)
	err := c.cc.Invoke(ctx, CloudFolder_CopyCloudFiles_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) ChargeSiteBuildStorage(ctx context.Context, in *ChargeSiteBuildStorageRequest, opts ...grpc.CallOption) (*ChargeSiteBuildStorageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ChargeSiteBuildStorageResponse)
	err := c.cc.Invoke(ctx, CloudFolder_ChargeSiteBuildStorage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) ReleaseSiteBuildStorage(ctx context.Context, in *ReleaseSiteBuildStorageRequest, opts ...grpc.CallOption) (*ReleaseSiteBuildStorageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ReleaseSiteBuildStorageResponse)
	err := c.cc.Invoke(ctx, CloudFolder_ReleaseSiteBuildStorage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) ChargeSiteContentStorage(ctx context.Context, in *ChargeSiteContentStorageRequest, opts ...grpc.CallOption) (*ChargeSiteBuildStorageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ChargeSiteBuildStorageResponse)
	err := c.cc.Invoke(ctx, CloudFolder_ChargeSiteContentStorage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *cloudFolderClient) ReleaseSiteContentStorage(ctx context.Context, in *ReleaseSiteBuildStorageRequest, opts ...grpc.CallOption) (*ReleaseSiteBuildStorageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ReleaseSiteBuildStorageResponse)
	err := c.cc.Invoke(ctx, CloudFolder_ReleaseSiteContentStorage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type CloudFolderServer interface {
	GetCloudImages(context.Context, *GetCloudImagesRequest) (*GetCloudImagesResponse, error)
	GetUploadURL(context.Context, *GetUploadURLRequest) (*GetUploadURLResponse, error)
	SaveCloudFile(context.Context, *SaveCloudFileRequest) (*SaveCloudFileResponse, error)
	GetCloudFilesByKeys(context.Context, *GetCloudFilesByKeysRequest) (*GetCloudFilesByKeysResponse, error)
	CheckCloudStorage(context.Context, *CheckCloudStorageRequest) (*CheckCloudStorageResponse, error)
	DeleteCloudFiles(context.Context, *DeleteCloudFilesRequest) (*DeleteCloudFilesResponse, error)
	DeleteCloudFilesByKeys(context.Context, *DeleteCloudFilesByKeysRequest) (*DeleteCloudFilesByKeysResponse, error)
	CopyCloudFiles(context.Context, *CopyCloudFilesRequest) (*CopyCloudFilesResponse, error)
	ChargeSiteBuildStorage(context.Context, *ChargeSiteBuildStorageRequest) (*ChargeSiteBuildStorageResponse, error)
	ReleaseSiteBuildStorage(context.Context, *ReleaseSiteBuildStorageRequest) (*ReleaseSiteBuildStorageResponse, error)
	ChargeSiteContentStorage(context.Context, *ChargeSiteContentStorageRequest) (*ChargeSiteBuildStorageResponse, error)
	ReleaseSiteContentStorage(context.Context, *ReleaseSiteBuildStorageRequest) (*ReleaseSiteBuildStorageResponse, error)
	mustEmbedUnimplementedCloudFolderServer()
}

type UnimplementedCloudFolderServer struct{}

func (UnimplementedCloudFolderServer) GetCloudImages(context.Context, *GetCloudImagesRequest) (*GetCloudImagesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetCloudImages not implemented")
}
func (UnimplementedCloudFolderServer) GetUploadURL(context.Context, *GetUploadURLRequest) (*GetUploadURLResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetUploadURL not implemented")
}
func (UnimplementedCloudFolderServer) SaveCloudFile(context.Context, *SaveCloudFileRequest) (*SaveCloudFileResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SaveCloudFile not implemented")
}
func (UnimplementedCloudFolderServer) GetCloudFilesByKeys(context.Context, *GetCloudFilesByKeysRequest) (*GetCloudFilesByKeysResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetCloudFilesByKeys not implemented")
}
func (UnimplementedCloudFolderServer) CheckCloudStorage(context.Context, *CheckCloudStorageRequest) (*CheckCloudStorageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CheckCloudStorage not implemented")
}
func (UnimplementedCloudFolderServer) DeleteCloudFiles(context.Context, *DeleteCloudFilesRequest) (*DeleteCloudFilesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeleteCloudFiles not implemented")
}
func (UnimplementedCloudFolderServer) DeleteCloudFilesByKeys(context.Context, *DeleteCloudFilesByKeysRequest) (*DeleteCloudFilesByKeysResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeleteCloudFilesByKeys not implemented")
}
func (UnimplementedCloudFolderServer) CopyCloudFiles(context.Context, *CopyCloudFilesRequest) (*CopyCloudFilesResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CopyCloudFiles not implemented")
}
func (UnimplementedCloudFolderServer) ChargeSiteBuildStorage(context.Context, *ChargeSiteBuildStorageRequest) (*ChargeSiteBuildStorageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ChargeSiteBuildStorage not implemented")
}
func (UnimplementedCloudFolderServer) ReleaseSiteBuildStorage(context.Context, *ReleaseSiteBuildStorageRequest) (*ReleaseSiteBuildStorageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReleaseSiteBuildStorage not implemented")
}
func (UnimplementedCloudFolderServer) ChargeSiteContentStorage(context.Context, *ChargeSiteContentStorageRequest) (*ChargeSiteBuildStorageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ChargeSiteContentStorage not implemented")
}
func (UnimplementedCloudFolderServer) ReleaseSiteContentStorage(context.Context, *ReleaseSiteBuildStorageRequest) (*ReleaseSiteBuildStorageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ReleaseSiteContentStorage not implemented")
}
func (UnimplementedCloudFolderServer) mustEmbedUnimplementedCloudFolderServer() {}
func (UnimplementedCloudFolderServer) testEmbeddedByValue()                     {}

type UnsafeCloudFolderServer interface {
	mustEmbedUnimplementedCloudFolderServer()
}

func RegisterCloudFolderServer(s grpc.ServiceRegistrar, srv CloudFolderServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&CloudFolder_ServiceDesc, srv)
}

func _CloudFolder_GetCloudImages_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetCloudImagesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).GetCloudImages(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_GetCloudImages_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).GetCloudImages(ctx, req.(*GetCloudImagesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_GetUploadURL_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUploadURLRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).GetUploadURL(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_GetUploadURL_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).GetUploadURL(ctx, req.(*GetUploadURLRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_SaveCloudFile_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SaveCloudFileRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).SaveCloudFile(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_SaveCloudFile_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).SaveCloudFile(ctx, req.(*SaveCloudFileRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_GetCloudFilesByKeys_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetCloudFilesByKeysRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).GetCloudFilesByKeys(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_GetCloudFilesByKeys_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).GetCloudFilesByKeys(ctx, req.(*GetCloudFilesByKeysRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_CheckCloudStorage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CheckCloudStorageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).CheckCloudStorage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_CheckCloudStorage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).CheckCloudStorage(ctx, req.(*CheckCloudStorageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_DeleteCloudFiles_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeleteCloudFilesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).DeleteCloudFiles(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_DeleteCloudFiles_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).DeleteCloudFiles(ctx, req.(*DeleteCloudFilesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_DeleteCloudFilesByKeys_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeleteCloudFilesByKeysRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).DeleteCloudFilesByKeys(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_DeleteCloudFilesByKeys_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).DeleteCloudFilesByKeys(ctx, req.(*DeleteCloudFilesByKeysRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_CopyCloudFiles_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CopyCloudFilesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).CopyCloudFiles(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_CopyCloudFiles_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).CopyCloudFiles(ctx, req.(*CopyCloudFilesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_ChargeSiteBuildStorage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ChargeSiteBuildStorageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).ChargeSiteBuildStorage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_ChargeSiteBuildStorage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).ChargeSiteBuildStorage(ctx, req.(*ChargeSiteBuildStorageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_ReleaseSiteBuildStorage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReleaseSiteBuildStorageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).ReleaseSiteBuildStorage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_ReleaseSiteBuildStorage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).ReleaseSiteBuildStorage(ctx, req.(*ReleaseSiteBuildStorageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_ChargeSiteContentStorage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ChargeSiteContentStorageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).ChargeSiteContentStorage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_ChargeSiteContentStorage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).ChargeSiteContentStorage(ctx, req.(*ChargeSiteContentStorageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CloudFolder_ReleaseSiteContentStorage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReleaseSiteBuildStorageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CloudFolderServer).ReleaseSiteContentStorage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CloudFolder_ReleaseSiteContentStorage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CloudFolderServer).ReleaseSiteContentStorage(ctx, req.(*ReleaseSiteBuildStorageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var CloudFolder_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "pb.CloudFolder",
	HandlerType: (*CloudFolderServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetCloudImages",
			Handler:    _CloudFolder_GetCloudImages_Handler,
		},
		{
			MethodName: "GetUploadURL",
			Handler:    _CloudFolder_GetUploadURL_Handler,
		},
		{
			MethodName: "SaveCloudFile",
			Handler:    _CloudFolder_SaveCloudFile_Handler,
		},
		{
			MethodName: "GetCloudFilesByKeys",
			Handler:    _CloudFolder_GetCloudFilesByKeys_Handler,
		},
		{
			MethodName: "CheckCloudStorage",
			Handler:    _CloudFolder_CheckCloudStorage_Handler,
		},
		{
			MethodName: "DeleteCloudFiles",
			Handler:    _CloudFolder_DeleteCloudFiles_Handler,
		},
		{
			MethodName: "DeleteCloudFilesByKeys",
			Handler:    _CloudFolder_DeleteCloudFilesByKeys_Handler,
		},
		{
			MethodName: "CopyCloudFiles",
			Handler:    _CloudFolder_CopyCloudFiles_Handler,
		},
		{
			MethodName: "ChargeSiteBuildStorage",
			Handler:    _CloudFolder_ChargeSiteBuildStorage_Handler,
		},
		{
			MethodName: "ReleaseSiteBuildStorage",
			Handler:    _CloudFolder_ReleaseSiteBuildStorage_Handler,
		},
		{
			MethodName: "ChargeSiteContentStorage",
			Handler:    _CloudFolder_ChargeSiteContentStorage_Handler,
		},
		{
			MethodName: "ReleaseSiteContentStorage",
			Handler:    _CloudFolder_ReleaseSiteContentStorage_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "cloud_folder.proto",
}
