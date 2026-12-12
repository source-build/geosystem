package grpc

import (
	"context"
	"time"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/online/internal/conn"
	"sourcebuild.cn/code/microservices/online/internal/conn/device"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

type DeviceLogic struct {
	onlinepb.UnimplementedDeviceServer
	svcCtx *svc.ServiceContext
}

func (d DeviceLogic) GetIdleDevice(ctx context.Context, _ *onlinepb.GetIdleDeviceRequest) (*onlinepb.GetIdleDeviceResponse, error) {
	listKey := device.DeviceOnlineListKey()
	hashKey := device.DeviceOnlineKey()
	rrKey := device.DeviceRoundRobinKey()

	const maxRetry = 32

	for i := 0; i < maxRetry; i++ {
		listLen, err := d.svcCtx.Redis.LLen(ctx, listKey).Result()
		if err != nil {
			flog.Error("获取设备在线列表长度失败", zap.Error(err))
			return nil, status.Error(codes.Internal, "获取设备在线列表失败")
		}
		if listLen == 0 {
			return &onlinepb.GetIdleDeviceResponse{Available: false}, nil
		}

		idx, err := d.svcCtx.Redis.Incr(ctx, rrKey).Result()
		if err != nil {
			flog.Error("递增轮询索引失败", zap.Error(err))
			return nil, status.Error(codes.Internal, "获取轮询索引失败")
		}

		targetIndex := (idx - 1) % listLen
		if targetIndex < 0 {
			targetIndex = 0
		}

		deviceCode, err := d.svcCtx.Redis.LIndex(ctx, listKey, targetIndex).Result()
		if err != nil {
			flog.Error("获取设备编码失败", zap.Error(err))
			continue
		}

		exists, err := d.svcCtx.Redis.HExists(ctx, hashKey, deviceCode).Result()
		if err != nil {
			flog.Error("验证设备在线状态失败", zap.Error(err))
			continue
		}

		if exists {
			return &onlinepb.GetIdleDeviceResponse{
				DeviceCode: deviceCode,
				Available:  true,
			}, nil
		}

		d.svcCtx.Redis.LRem(ctx, listKey, 1, deviceCode)
	}

	return &onlinepb.GetIdleDeviceResponse{Available: false}, nil
}

func (d DeviceLogic) SendDeviceRequest(ctx context.Context, req *onlinepb.SendDeviceRequestRequest) (*onlinepb.SendDeviceRequestResponse, error) {
	if req.DeviceCode == "" {
		return nil, status.Error(codes.InvalidArgument, "设备编码不能为空")
	}
	if req.Action == "" {
		return nil, status.Error(codes.InvalidArgument, "操作类型不能为空")
	}

	var opts []time.Duration
	if req.TimeoutSeconds > 0 {
		opts = append(opts, time.Duration(req.TimeoutSeconds)*time.Second)
	}

	result, err := conn.SendToDeviceAndWait(req.DeviceCode, conn.MessageAction(req.Action), req.Data, opts...)
	if err != nil {
		flog.Error("发送设备请求失败",
			zap.String("deviceCode", req.DeviceCode),
			zap.String("action", req.Action),
			zap.Error(err))
		return nil, status.Error(codes.Internal, "设备请求失败")
	}

	return &onlinepb.SendDeviceRequestResponse{
		Data: string(result),
	}, nil
}

func (d DeviceLogic) NotifyDevice(ctx context.Context, req *onlinepb.NotifyDeviceRequest) (*onlinepb.NotifyDeviceResponse, error) {
	if req.DeviceCode == "" {
		return nil, status.Error(codes.InvalidArgument, "设备编码不能为空")
	}
	if req.Action == "" {
		return nil, status.Error(codes.InvalidArgument, "操作类型不能为空")
	}

	err := conn.SendToDeviceOnly(req.DeviceCode, conn.MessageAction(req.Action), req.Data)
	if err != nil {
		flog.Error("通知设备失败",
			zap.String("deviceCode", req.DeviceCode),
			zap.String("action", req.Action),
			zap.Error(err))
		return &onlinepb.NotifyDeviceResponse{Success: false}, nil
	}

	return &onlinepb.NotifyDeviceResponse{Success: true}, nil
}
