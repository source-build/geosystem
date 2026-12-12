package logic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type ApplicationAgreementLogic struct {
	DB *gorm.DB
}

// CreateApplicationAgreement 创建应用协议
func (l *ApplicationAgreementLogic) CreateApplicationAgreement(request types.CreateApplicationAgreementRequest) (any, error) {
	agreement := models.ApplicationAgreement{
		Name:    request.Name,
		Key:     request.Key,
		Content: request.Content,
	}

	err := l.DB.Create(&agreement).Error
	if err != nil {
		flog.Error("创建应用协议失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建应用协议失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "创建成功",
	}, nil
}

// UpdateApplicationAgreement 更新应用协议
func (l *ApplicationAgreementLogic) UpdateApplicationAgreement(request types.UpdateApplicationAgreementRequest) (any, error) {
	var agreement models.ApplicationAgreement
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&agreement, "id = ?", request.ID))
	if err != nil {
		flog.Error("查询应用协议失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "协议不存在")
	}

	updates := map[string]interface{}{
		"name":    request.Name,
		"key":     request.Key,
		"content": request.Content,
	}
	err = l.DB.Model(&agreement).Updates(updates).Error
	if err != nil {
		flog.Error("更新应用协议失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "更新成功",
	}, nil
}

// GetApplicationAgreement 获取应用协议
func (l *ApplicationAgreementLogic) GetApplicationAgreement(key string) (any, error) {
	var agreement models.ApplicationAgreement
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("`key` = ?", key).Take(&agreement))
	if err != nil {
		flog.Error("查询应用协议失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(10405, "协议不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: agreement,
	}, nil
}
