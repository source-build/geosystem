package logic

import (
	"context"
	"fmt"
	"os"

	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/wechat"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

type WechatWebLogic struct {
	Svc *svc.ServiceContext
}

// QueryWechatWebMenu 查询微信公众号菜单
func (l *WechatWebLogic) QueryWechatWebMenu() (any, error) {
	key := fmt.Sprintf("/%s/config/wechatWebConfig", os.Getenv("NAMESPACE"))
	res, err := l.Svc.Etcd.Get(context.Background(), key)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if res.Count == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "暂无配置",
		}, nil
	}

	var value string
	for _, kv := range res.Kvs {
		value = string(kv.Value)
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: value,
	}, nil
}

// SaveWechatWebMenu 保存微信公众号菜单
func (l *WechatWebLogic) SaveWechatWebMenu(request types.SaveWechatWebMenuRequest) (any, error) {
	key := fmt.Sprintf("/%s/config/wechatWebConfig", os.Getenv("NAMESPACE"))
	_, err := l.Svc.Etcd.Put(context.Background(), key, request.Data)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
	}, nil
}

// ReleaseWechatWebMenu 发布微信公众号菜单
func (l *WechatWebLogic) ReleaseWechatWebMenu() (any, error) {
	key := fmt.Sprintf("/%s/config/wechatWebConfig", os.Getenv("NAMESPACE"))
	res, err := l.Svc.Etcd.Get(context.Background(), key)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if res.Count == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "发布失败，找不到菜单配置信息")
	}

	var str string
	for _, kv := range res.Kvs {
		str = string(kv.Value)
		break
	}

	var values []map[string]interface{}
	if err := json.Unmarshal([]byte(str), &values); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var buttons []map[string]interface{}

	for _, value := range values {
		name := value["name"].(string)
		if name == "" {
			continue
		}

		obj := map[string]interface{}{
			"name": name,
		}

		isUseChild := value["isUseChild"].(bool)
		if isUseChild {
			children := value["children"].([]interface{})

			var subButton []map[string]interface{}
			for _, child := range children {
				c, ok := child.(map[string]interface{})
				if !ok {
					continue
				}

				cName := c["name"].(string)
				if cName == "" {
					continue
				}

				cType := c["type"].(float64)

				if cType == 1 {
					subButton = append(subButton, map[string]interface{}{
						"type": "view",
						"name": cName,
						"url":  c["url"],
					})
				}
			}

			obj["sub_button"] = subButton
			buttons = append(buttons, obj)
			continue
		}

		t := value["type"].(float64)

		if t == 1 {
			obj["type"] = "view"
			obj["url"] = value["url"]
		}

		buttons = append(buttons, obj)
	}

	accessToken, _, err := wechat.GetOffiaccountAccessToken()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	response, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/menu/create?access_token=%s", accessToken), fit.H{
		"button": buttons,
	}).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	var result map[string]interface{}
	if err := json.Unmarshal(response, &result); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	code, ok := result["errcode"].(float64)
	if code != 0 || !ok {
		return fres.InternalErrResp(fres.StatusInternalErr, result["errmsg"].(string))
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "发布成功",
	}, nil
}
