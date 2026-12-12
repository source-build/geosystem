package logic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type SystemRoleGroupLogic struct {
	DB *gorm.DB
}

// CreateSystemRoleGroup 创建角色组
func (l *SystemRoleGroupLogic) CreateSystemRoleGroup(req types.SystemRoleGroupRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("alias = ?", req.Alias), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "别名已存在")
	}

	if err = l.DB.Create(&models.SystemRole{
		Number:   req.Number,
		Type:     2,
		ParentId: 0,
		Label:    req.Label,
		Alias:    req.Alias,
		Describe: req.Describe,
		Status:   req.Status,
	}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UpdateSystemRoleGroup 编辑角色组
func (l *SystemRoleGroupLogic) UpdateSystemRoleGroup(id string, req types.SystemRoleGroupRequest) (any, error) {
	var group models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,alias").Take(&group, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色组不存在")
	}

	if group.Alias != req.Alias {
		count, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("alias = ?", req.Alias), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if count > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "别名已存在")
		}
	}

	err = l.DB.Model(&group).Updates(map[string]interface{}{
		"number":   req.Number,
		"label":    req.Label,
		"alias":    req.Alias,
		"describe": req.Describe,
		"status":   req.Status,
	}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeleteSystemRoleGroup 删除角色组
func (l *SystemRoleGroupLogic) DeleteSystemRoleGroup(id string) (any, error) {
	var group models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&group, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色组不存在")
	}

	count, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("parent_id = ?", group.ID), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "该角色组下存在角色，无法删除")
	}

	if err := l.DB.Unscoped().Delete(&group).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// SystemRoleGroupList 角色组列表
func (l *SystemRoleGroupLogic) SystemRoleGroupList(req types.SystemRoleGroupListRequest) (any, error) {
	var groups []map[string]any
	tx := l.DB.Where("type = 2").Model(&models.SystemRole{})
	if req.Keyword != "" {
		tx = tx.Where("label LIKE ?", "%"+req.Keyword+"%")
	}

	if err := fit.HandleGormQueryError(tx.Order("number DESC").Find(&groups).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: groups,
	}, nil
}
