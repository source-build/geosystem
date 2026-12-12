package logic

import (
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/authentication/api/internal/types"
	"sourcebuild.cn/code/microservices/authentication/casbin"
	"sourcebuild.cn/code/microservices/authentication/models"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
)

type ApiResourceLogic struct {
	DB *gorm.DB
}

// ApiResourceList 资源列表
func (l *ApiResourceLogic) ApiResourceList() (any, error) {
	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.ApiResource{}).Order("created_at DESC").Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	for _, row := range rows {
		if row["mode"].(uint8) != 1 {
			continue
		}

		resource := row["resource"].(string)
		filteredNamedPolicy, err := casbin.RBACEnforcer.GetFilteredNamedPolicy("p", 1, resource)
		if err != nil {
			flog.Error("", zap.Error(err))
			continue
		}

		if len(filteredNamedPolicy) > 0 {
			row["role_policy"] = filteredNamedPolicy
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: rows,
	}, nil
}

// AddApiResource 新增资源
func (l *ApiResourceLogic) AddApiResource(request types.CommonResourceRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.ApiResource{}).Where("resource = ? AND mode = ? AND parent_id = ?", request.Resource, request.Mode, request.ParentId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源已存在")
	}

	if err := l.DB.Create(&models.ApiResource{
		Resource: request.Resource,
		Describe: request.Describe,
		Type:     request.Type,
		Mode:     request.Mode,
		ParentId: request.ParentId,
		Method:   strings.ToUpper(request.Methods),
	}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditApiResource 编辑资源
func (l *ApiResourceLogic) EditApiResource(id string, request types.CommonResourceRequest) (any, error) {
	var ar models.ApiResource
	arTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&ar, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if arTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	var oldRules []models.ApiRule
	if err = fit.HandleGormQueryError(l.DB.Where("v1 = ?", request.Resource).Find(&oldRules).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var methodStr string
	if request.Methods == "*" {
		methodStr = "*"
	} else {
		mes := strings.Split(request.Methods, ",")
		if len(mes) == 1 {
			methodStr = mes[0]
		} else {
			for i, me := range mes {
				methodStr += "(" + me + ")"
				if i != len(mes)-1 {
					methodStr += "|"
				}
			}
		}
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		err = l.DB.Updates(&models.ApiResource{
			Model: gorm.Model{
				ID: ar.ID,
			},
			ParentId: request.ParentId,
			Resource: request.Resource,
			Describe: request.Describe,
			Method:   request.Methods,
			Type:     request.Type,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if len(oldRules) > 0 {
			var oldPolicy [][]string
			var newPolicy [][]string
			for _, rule := range oldRules {
				oldPolicy = append(oldPolicy, []string{rule.V0, rule.V1, rule.V2})
				newPolicy = append(newPolicy, []string{rule.V0, rule.V1, methodStr})
			}

			if _, err = casbin.RBACEnforcer.UpdatePolicies(oldPolicy, newPolicy); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeleteApiResource 删除资源
func (l *ApiResourceLogic) DeleteApiResource(id string) (any, error) {
	db := l.DB
	var apiResource models.ApiResource
	queryArTx, err := fit.HandleGormQueryErrorFromTx(db.Take(&apiResource, "id = ?", id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if queryArTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if apiResource.Mode == 2 {
		var count int64
		if fit.HandleGormQueryError(db.Model(&models.ApiResource{}).Where("parent_id = ?", apiResource.ID).Limit(1).Count(&count).Error) != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if count > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "只能删除空目录")
		}
	}

	var rules []models.ApiRule
	if err := fit.HandleGormQueryError(db.Where("v1 = ?", apiResource.Resource).Find(&rules).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if res := db.Unscoped().Delete(&apiResource); res.Error != nil {
			flog.Error("", zap.Error(err))
			return res.Error
		}

		if _, err := casbin.RBACEnforcer.RemoveFilteredPolicy(1, apiResource.Resource); err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if len(rules) > 0 {
			var policy [][]string
			for _, rule := range rules {
				policy = append(policy, []string{rule.V0, rule.V1, rule.V2})
			}

			if _, err := casbin.RBACEnforcer.RemovePolicies(policy); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UpdateApiResourceDescribe 更新资源描述
func (l *ApiResourceLogic) UpdateApiResourceDescribe(id string, request types.UpdateDescribeRequest) (any, error) {
	var ar models.ApiResource
	arTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&ar, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if arTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if err = l.DB.Model(&ar).Update("describe", request.Describe).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UpdateApiResource 更新资源（仅目录类型）
func (l *ApiResourceLogic) UpdateApiResource(id string, request types.UpdateResourceRequest) (any, error) {
	var ar models.ApiResource
	arTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id", "mode").Take(&ar, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if arTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if ar.Mode != 2 {
		return fres.ClientErrResp(fres.StatusClientErr, "只有目录类型才能修改资源名称")
	}

	if err = l.DB.Model(&ar).Update("resource", request.Resource).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
