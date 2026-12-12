package logic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func (l *SettingConfigLogic) mediaResourcesConfig(userID string) (any, error) {
	if userID != "1" {
		return fres.ClientErrResp(fres.StatusClientErr, "只有超级管理员可以查看平台媒体资源配置")
	}
	token, err := mediaresources.Token(l.Ctx, l.Svc.Etcd)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取媒体资源配置失败", err)
	}
	result := fit.H{"configured": token != ""}
	if token != "" {
		ctx, cancel := context.WithTimeout(l.Ctx, 8*time.Second)
		defer cancel()
		payload, err := mediaresources.Request(ctx, mediaresources.DefaultClient, token, http.MethodGet, "/balance", "", "", nil)
		var data struct {
			Amount *int64 `json:"balance_fen"`
		}
		if err != nil {
			var failure mediaresources.Failure
			if errors.As(err, &failure) {
				result["balance_error"] = failure.Message
			} else {
				result["balance_error"] = "查询余额失败"
			}
		} else if err := json.Unmarshal(payload, &data); err != nil || data.Amount == nil || *data.Amount < 0 {
			result["balance_error"] = "主系统返回的余额无效"
		} else {
			result["balance_fen"] = *data.Amount
		}
	}
	return fres.OkResp(fres.StatusOK, "查询成功", result)
}

func (l *SettingConfigLogic) saveMediaResourcesConfig(request types.SaveConfigRequest, userID string) (any, error) {
	if userID != "1" {
		return fres.ClientErrResp(fres.StatusClientErr, "只有超级管理员可以修改平台媒体资源配置")
	}
	token, _ := request.Config["token"].(string)
	if err := mediaresources.SaveToken(l.Ctx, l.Svc.Etcd, token); err != nil {
		var failure mediaresources.Failure
		if errors.As(err, &failure) {
			return fres.ClientErrResp(fres.StatusClientErr, failure.Message)
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "保存媒体资源配置失败", err)
	}
	return fres.OkResp(fres.StatusOK, "保存成功")
}
