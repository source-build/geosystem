package logic

import (
	"context"

	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/authentication/casbin"
	"sourcebuild.cn/code/microservices/authentication/rpc/internal/svc"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
)

type RoutePermissionLogic struct {
	authenticationpb.UnimplementedRoutePermissionServer
	svcCtx *svc.ServiceContext
}

func NewRoutePermissionLogic(svcCtx *svc.ServiceContext) *RoutePermissionLogic {
	return &RoutePermissionLogic{svcCtx: svcCtx}
}

func (r RoutePermissionLogic) Enforce(_ context.Context, request *authenticationpb.EnforceRequest) (*authenticationpb.EnforceResponse, error) {
	if request.Sub == "" {
		request.Sub = "user"
		if request.SubType == "tu" {
			request.SubType = "tu"
		}
	}

	obj := request.Obj

	resourceName := casbin.MatchResourceName(request.Obj, request.Act)
	if resourceName != "" {
		obj = resourceName
	}

	ok, err := casbin.RBACEnforcer.Enforce(request.Sub, obj, request.Act)
	if err != nil {
		return &authenticationpb.EnforceResponse{
			Code: fres.StatusInternalErr,
			Msg:  "认证失败",
		}, err
	}

	if ok {
		return &authenticationpb.EnforceResponse{
			Code: fres.StatusOK,
			Msg:  "OK",
		}, nil
	}

	patternNames := casbin.MatchResourceNameByPattern(request.Obj, request.Act)
	for _, name := range patternNames {
		if name == resourceName {
			continue
		}
		ok, err = casbin.RBACEnforcer.Enforce(request.Sub, name, request.Act)
		if err != nil {
			return &authenticationpb.EnforceResponse{
				Code: fres.StatusInternalErr,
				Msg:  "认证失败",
			}, err
		}
		if ok {
			return &authenticationpb.EnforceResponse{
				Code: fres.StatusOK,
				Msg:  "OK",
			}, nil
		}
	}

	return &authenticationpb.EnforceResponse{
		Code: 400,
		Msg:  "您没有足够的权限进行此操作",
	}, nil
}

func (r RoutePermissionLogic) DistributeRole(_ context.Context, request *authenticationpb.DistributeRoleRequest) (*authenticationpb.RoutePerMissionResponse, error) {
	ok, err := casbin.RBACEnforcer.AddGroupingPolicy(request.Sub, request.Role)
	if err != nil {
		return &authenticationpb.RoutePerMissionResponse{
			Code: 500,
			Msg:  "操作失败",
		}, err
	}

	msg := "操作成功"
	if !ok {
		msg = "操作失败，权限已存在!"
	}

	return &authenticationpb.RoutePerMissionResponse{
		Code: fres.StatusOK,
		Msg:  msg,
	}, nil
}
