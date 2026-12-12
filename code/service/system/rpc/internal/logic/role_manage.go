package logic

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
	"sourcebuild.cn/code/microservices/system/models"
	"sourcebuild.cn/code/microservices/system/rpc/internal/svc"
)

type RoleManageLogic struct {
	systempb.UnimplementedRoleManageServer
	svcCtx *svc.ServiceContext
}

func NewRoleManageLogic(svcCtx *svc.ServiceContext) *RoleManageLogic {
	return &RoleManageLogic{svcCtx: svcCtx}
}

func (r RoleManageLogic) GetRoleInfoById(ctx context.Context, request *systempb.CommonRoleIdRequest) (*systempb.CommonRoleManageResponse, error) {
	var roleInfo models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(r.svcCtx.DB.WithContext(ctx).Where("id = ?", request.Id).Take(&roleInfo))
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("角色不存在")
	}
	rest, err := json.Marshal(&roleInfo)
	if err != nil {
		return nil, err
	}

	return &systempb.CommonRoleManageResponse{
		Result: rest,
	}, nil
}

func (r RoleManageLogic) GetRoleInfoByAlias(ctx context.Context, request *systempb.CommonRoleAliasRequest) (*systempb.CommonRoleManageResponse, error) {
	var roleInfo models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(r.svcCtx.DB.WithContext(ctx).Where("alias = ?", request.Alias).Take(&roleInfo))
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("角色不存在")
	}
	rest, err := json.Marshal(&roleInfo)
	if err != nil {
		return nil, err
	}

	return &systempb.CommonRoleManageResponse{
		Result: rest,
	}, nil
}

func (r RoleManageLogic) GetRolesById(ctx context.Context, request *systempb.CommonRoleIdRequest) (*systempb.CommonRoleManageResponse, error) {
	var roles []models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(r.svcCtx.DB.WithContext(ctx).Where("id = ? OR parent_id = ?", request.Id, request.Id).Order("type DESC").Find(&roles))
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("角色不存在")
	}

	rest, err := json.Marshal(&roles)
	if err != nil {
		return nil, err
	}

	return &systempb.CommonRoleManageResponse{
		Result: rest,
	}, nil
}

func (r RoleManageLogic) CheckRoleExist(ctx context.Context, request *systempb.CheckRoleExistRequest) (*systempb.CheckRoleExistResponse, error) {
	var count int64
	err := fit.HandleGormQueryError(r.svcCtx.DB.WithContext(ctx).Model(&models.SystemRole{}).Where("alias = ? AND status = ?", request.Role, 1).Limit(1).Count(&count).Error)
	if err != nil {
		flog.Error("CheckRoleExist count error", zap.Error(err))
		return nil, err
	}

	return &systempb.CheckRoleExistResponse{
		Exist: count > 0,
	}, nil
}
