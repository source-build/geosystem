package logic

import (
	"context"

	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/common"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type IpLocationLogic struct {
	userpb.UnimplementedIpLocationServer
	svcCtx *svc.ServiceContext
}

func NewIpLocationLogic(svcCtx *svc.ServiceContext) *IpLocationLogic {
	return &IpLocationLogic{svcCtx: svcCtx}
}

func (l *IpLocationLogic) GetIpLocation(_ context.Context, req *userpb.GetIpLocationRequest) (*userpb.GetIpLocationResponse, error) {
	result, err := common.NewIp2region(req.Ip)
	if err != nil {
		return nil, err
	}
	return &userpb.GetIpLocationResponse{
		Country:   result.Country,
		Provinces: result.Provinces,
		City:      result.City,
	}, nil
}
