package logic

import (
	"context"

	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/receiver"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

type CustomerPromptSyncLogic struct {
	Ctx context.Context
	Svc *svc.ServiceContext
}

// SyncPrompts 覆盖客户提示词配置
func (l *CustomerPromptSyncLogic) SyncPrompts() (any, error) {
	config, err := receiver.LoadMainStationConfig()
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "请先完善主站配置："+err.Error())
	}
	prompts, err := receiver.FetchMainPrompts(l.Ctx, config)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "同步主站提示词失败", err)
	}
	return (&SettingConfigLogic{Ctx: l.Ctx, Svc: l.Svc}).SaveRemoteConfig(types.SaveRemoteConfigRequest{
		Name: "prompts", Config: prompts, ToCache: true,
	})
}
