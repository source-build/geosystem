package logic

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type LoginInfoLogic struct {
	userpb.UnimplementedLoginInfoServer
	svcCtx *svc.ServiceContext
}

func NewLoginInfoLogic(svcCtx *svc.ServiceContext) *LoginInfoLogic {
	return &LoginInfoLogic{svcCtx: svcCtx}
}

func (l LoginInfoLogic) GetLoginRecord(ctx context.Context, request *userpb.LoginRecordRequest) (*userpb.LoginInfoResponse, error) {
	var loginRecord models.LoginRecord
	tx, err := fit.HandleGormQueryErrorFromTx(l.svcCtx.DB.WithContext(ctx).Where("id = ?", request.Id).Take(&loginRecord))
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("用户不存在")
	}

	result, err := json.Marshal(&loginRecord)
	if err != nil {
		return nil, err
	}

	return &userpb.LoginInfoResponse{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: result,
	}, nil
}

func (l LoginInfoLogic) GetLoginDevice(ctx context.Context, request *userpb.LoginDeviceRequest) (*userpb.LoginInfoResponse, error) {
	var loginDeviceAdmin models.LoginDeviceManage
	loginDeviceAdminTx, err := fit.HandleGormQueryErrorFromTx(l.svcCtx.DB.WithContext(ctx).Take(&loginDeviceAdmin, request.Id))
	if err != nil {
		return nil, err
	}

	if loginDeviceAdminTx.RowsAffected == 0 {
		return &userpb.LoginInfoResponse{
			Code: 1,
			Msg:  "Data.Not",
		}, nil
	}

	result, err := json.Marshal(&loginDeviceAdmin)
	if err != nil {
		return nil, err
	}

	return &userpb.LoginInfoResponse{
		Code:   0,
		Result: result,
	}, nil
}
