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
)

type ApiPolicyLogic struct {
	DB *gorm.DB
}

// PolicyList 获取策略列表
func (l *ApiPolicyLogic) PolicyList() (any, error) {
	rest, err := casbin.RBACEnforcer.GetPolicy()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取策略列表失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: rest,
	}, nil
}

// AddPolicy 增加策略
func (l *ApiPolicyLogic) AddPolicy(request types.AddPolicyRequest) (interface{}, error) {
	var apiResource models.ApiResource
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&apiResource, "id = ?", request.Obj))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "策略添加失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if apiResource.Type == 2 {
		return fres.InternalErrResp(fres.StatusInternalErr, "禁止将公开的资源作为策略")
	}

	if apiResource.Mode == 2 {
		return fres.InternalErrResp(fres.StatusInternalErr, "不支持将目录作为策略")
	}

	var methodStr string
	if apiResource.Method == "*" {
		methodStr = "*"
	} else {
		mes := strings.Split(apiResource.Method, ",")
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

	ok, err := casbin.RBACEnforcer.AddPolicy(request.Sub, apiResource.Resource, methodStr)
	if err != nil {
		if !ok {
			return fres.ClientErrResp(fres.StatusClientErr, "策略已存在")
		}

		return fres.InternalErrResp(fres.StatusInternalErr, "策略添加失败")
	}

	if !ok {
		return fres.ClientErrResp(fres.StatusClientErr, "策略已存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeletePolicy 删除策略
func (l *ApiPolicyLogic) DeletePolicy(request types.DeletePolicyRequest) (interface{}, error) {
	_, err := casbin.RBACEnforcer.RemovePolicy(request.Sub, request.Obj, request.Act)
	if err != nil {
		flog.Error("策略删除失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "策略删除失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
