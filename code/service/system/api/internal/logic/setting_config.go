package logic

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/api/internal/utils"
)

type SettingConfigLogic struct {
	Ctx context.Context
	Svc *svc.ServiceContext
}

// GetSettingConfig 获取配置
func (l *SettingConfigLogic) GetSettingConfig(key string, c *gin.Context) (any, error) {
	if key == mediaresources.ConfigKey {
		return l.mediaResourcesConfig(c.GetHeader("USER_ID"))
	}
	result := viper.GetStringMap(key)

	if key == "sms" || key == "idAuth" && result != nil {
		if c.Request.Header.Get("X-Demonstrate") != "" {
			utils.DesensitizeFields(result, []string{"apikey", "user", "sign", "appid", "appkey", "appcode", "apiurl"})
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

// SaveSettingConfig 保存配置
func (l *SettingConfigLogic) SaveSettingConfig(request types.SaveConfigRequest, userID string) (any, error) {
	if request.Key == mediaresources.ConfigKey {
		return l.saveMediaResourcesConfig(request, userID)
	}
	err := config.UpdateGlobalConfig(request.Key, request.Config)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "保存失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// GetSmsBalance 查询短信余额
func (l *SettingConfigLogic) GetSmsBalance(c *gin.Context) (any, error) {
	if c.Request.Header.Get("X-Demonstrate") != "" {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "演示环境下不允许查询余额",
		}, nil
	}

	submailAppid := viper.GetString("sms.platforms.submail.appid")
	submailAppkey := viper.GetString("sms.platforms.submail.appkey")
	var submailRes interface{}
	if submailAppid != "" && submailAppkey != "" {
		res, err := new(fit.HttpUtil).POST("https://api-v4.mysubmail.com/balance/sms", fit.H{
			"appid":     submailAppid,
			"signature": submailAppkey,
		}, "application/json").Body()
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		}

		submailRes = string(res)
	}

	smsbaoUser := viper.GetString("sms.platforms.smsbao.user")
	smsbaoApikey := viper.GetString("sms.platforms.smsbao.apikey")
	var smsbaoRes interface{}
	if smsbaoUser != "" && smsbaoApikey != "" {
		res, err := new(fit.HttpUtil).GET("https://www.smsbao.com/query", fit.H{
			"u": smsbaoUser,
			"p": smsbaoApikey,
		}).Body()
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		}

		smsbaoRes = string(res)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"submail": submailRes,
			"smsbao":  smsbaoRes,
		},
	}, nil
}

// GetObjectStorageDomain 获取对象存储域名
func (l *SettingConfigLogic) GetObjectStorageDomain() (any, error) {
	use := viper.GetString("storage.use")
	var domain string
	if use == "s3" {
		domain = viper.GetString("storage.s3.url")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: domain,
	}, nil
}

// IsExamineMode 当前是否是审核模式
func (l *SettingConfigLogic) IsExamineMode(t string) (any, error) {
	if t != "wx_mch_mp" && t != "alipay_mp" && t != "wx_mp" {
		return fres.ClientErrResp(fres.StatusClientErr, "参数错误")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: viper.GetBool(fmt.Sprintf("examine.%s.is", t)),
	}, nil
}

func remoteConfigEtcdKey(name string) string {
	return fmt.Sprintf("/%s/config/%s", os.Getenv("NAMESPACE"), name)
}

func remoteConfigRedisKey(name string) string {
	return fmt.Sprintf("%s:REMOTE_CONFIG:%s", rediskeys.Namespace, name)
}

// GetRemoteConfig 获取远程配置（从 etcd 读取）
func (l *SettingConfigLogic) GetRemoteConfig(req types.GetRemoteConfigRequest) (any, error) {
	key := remoteConfigEtcdKey(req.Name)

	resp, err := l.Svc.Etcd.Get(context.Background(), key)
	if err != nil {
		flog.Error("[etcd] get remote config failed", zap.String("key", key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	if len(resp.Kvs) == 0 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "查询成功",
			Result: fit.H{},
		}, nil
	}

	c := make(map[string]interface{})
	if err = json.Unmarshal(resp.Kvs[0].Value, &c); err != nil {
		flog.Error("[etcd] remote config unmarshal failed", zap.String("key", key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "配置解析失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: c,
	}, nil
}

// SaveRemoteConfig 修改远程配置（写入 etcd，可选同步写入 Redis）
func (l *SettingConfigLogic) SaveRemoteConfig(req types.SaveRemoteConfigRequest) (any, error) {
	key := remoteConfigEtcdKey(req.Name)

	data, err := json.Marshal(req.Config)
	if err != nil {
		flog.Error("[etcd] remote config marshal failed", zap.String("key", key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "配置序列化失败")
	}

	_, err = l.Svc.Etcd.Put(context.Background(), key, string(data))
	if err != nil {
		flog.Error("[etcd] put remote config failed", zap.String("key", key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "保存失败")
	}

	if req.ToCache {
		redisKey := remoteConfigRedisKey(strings.ToUpper(req.Name))
		fields := make(map[string]interface{}, len(req.Config))
		for k, v := range req.Config {
			fields[k] = fmt.Sprint(v)
		}
		if err = l.Svc.Redis.HSet(l.Ctx, redisKey, fields).Err(); err != nil {
			flog.Error("[redis] cache remote config failed", zap.String("key", redisKey), zap.Error(err))
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "保存成功",
	}, nil
}
