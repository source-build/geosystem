package logic

import (
	"context"
	"fmt"
	"os"

	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

type WechatConfigLogic struct {
	Svc *svc.ServiceContext
}

// GetWechatConfig 获取微信配置
func (l *WechatConfigLogic) GetWechatConfig() (any, error) {
	key := fmt.Sprintf("/%s/config/wechat", os.Getenv("NAMESPACE"))
	resp, err := l.Svc.Etcd.Get(context.Background(), key)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	if len(resp.Kvs) == 0 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "查询成功",
			Result: fit.H{},
		}, nil
	}

	config := make(map[string]interface{})
	if err = json.Unmarshal(resp.Kvs[0].Value, &config); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: config,
	}, nil
}

// SaveWechatConfig 保存微信配置
func (l *WechatConfigLogic) SaveWechatConfig(request types.ConfigRequest) (any, error) {
	key := fmt.Sprintf("/%s/config/wechat", os.Getenv("NAMESPACE"))
	config, err := json.Marshal(request.Config)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "保存失败")
	}

	_, err = l.Svc.Etcd.Put(context.Background(), key, string(config))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "保存失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
