package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/cache/wechatkeys"
)

func GetOffiaccountAccessToken() (accessToken string, expireAt int64, err error) {
	accessTokenKey := wechatkeys.NewWechat().AccessTokenKey()
	accessTokenResult, err := fit.RDB.HGetAll(context.Background(), accessTokenKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	if len(accessTokenResult) > 0 {
		expire, err := strconv.ParseInt(accessTokenResult["expire"], 10, 64)
		if err != nil {
			flog.Error("", zap.Error(err))
			_, err2 := fit.RDB.Del(context.Background(), accessTokenKey).Result()
			if err2 != nil {
				flog.Error("", zap.Error(err))
			}

			return "", 0, err
		}

		return accessTokenResult["token"], expire, nil
	}

	accessTokenParams := fit.H{
		"appid":      viper.GetString("wechat.web.appid"),
		"secret":     viper.GetString("wechat.web.app_secret"),
		"grant_type": "client_credential",
	}
	response, err := new(fit.HttpUtil).GET("https://api.weixin.qq.com/cgi-bin/token", accessTokenParams).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	var results map[string]interface{}
	err = json.Unmarshal(response, &results)
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	errCodeSource, ok := results["errcode"]
	if ok {
		errCode, ok := errCodeSource.(float64)
		if ok {
			switch errCode {
			case 40163:
				return "", 0, errors.New("code已被使用")
			case 40029:
				return "", 0, errors.New("无效的code")
			}
		}

		return "", 0, errors.New(fmt.Sprintf("服务异常,%s", results["errmsg"]))
	}

	accessTokenSource, ok := results["access_token"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	accessToken, ok = accessTokenSource.(string)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	expiresInSource, ok := results["expires_in"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	expiresIn, ok := expiresInSource.(float64)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	timestamp := carbon.Now().AddSeconds(int(expiresIn)).Timestamp()
	_, err = fit.RDB.HSet(context.Background(), accessTokenKey, "expire", timestamp, "token", accessToken).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	_, err = fit.RDB.Expire(context.Background(), accessTokenKey, time.Second*time.Duration(expiresIn)).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		_, err2 := fit.RDB.Del(context.Background(), accessTokenKey).Result()
		if err2 != nil {
			flog.Error("", zap.Error(err))
		}

		return "", 0, err
	}

	return accessToken, timestamp, nil
}

func GetMpAccessToken(confKey ...string) (accessToken string, expireAt int64, err error) {
	var accessTokenKey string

	accessTokenResult, err := fit.RDB.HGetAll(context.Background(), accessTokenKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	if len(accessTokenResult) > 0 {
		expire, err := strconv.ParseInt(accessTokenResult["expire"], 10, 64)
		if err != nil {
			flog.Error("", zap.Error(err))
			_, err2 := fit.RDB.Del(context.Background(), accessTokenKey).Result()
			if err2 != nil {
				flog.Error("", zap.Error(err))
			}

			return "", 0, err
		}

		return accessTokenResult["token"], expire, nil
	}

	mpConfKey := "mp"
	if len(confKey) > 0 {
		mpConfKey = confKey[0]
	}

	accessTokenParams := fit.H{
		"appid":      viper.GetString(fmt.Sprintf("wechat.%s.appid", mpConfKey)),
		"secret":     viper.GetString(fmt.Sprintf("wechat.%s.app_secret", mpConfKey)),
		"grant_type": "client_credential",
	}
	response, err := new(fit.HttpUtil).GET("https://api.weixin.qq.com/cgi-bin/token", accessTokenParams).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	var results map[string]interface{}
	err = json.Unmarshal(response, &results)
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	errCodeSource, ok := results["errcode"]
	if ok {
		errCode, ok := errCodeSource.(float64)
		if ok {
			switch errCode {
			case 40163:
				return "", 0, errors.New("code已被使用")
			case 40029:
				return "", 0, errors.New("无效的code")
			}
		}

		return "", 0, errors.New(fmt.Sprintf("服务异常,%s", results["errmsg"]))
	}

	accessTokenSource, ok := results["access_token"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	accessToken, ok = accessTokenSource.(string)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	expiresInSource, ok := results["expires_in"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	expiresIn, ok := expiresInSource.(float64)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	timestamp := carbon.Now().AddSeconds(int(expiresIn)).Timestamp()
	_, err = fit.RDB.HSet(context.Background(), accessTokenKey, "expire", timestamp, "token", accessToken).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	_, err = fit.RDB.Expire(context.Background(), accessTokenKey, time.Second*time.Duration(expiresIn)).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		_, err2 := fit.RDB.Del(context.Background(), accessTokenKey).Result()
		if err2 != nil {
			flog.Error("", zap.Error(err))
		}

		return "", 0, err
	}

	return accessToken, timestamp, nil
}

func GetMchMpAccessToken() (accessToken string, expireAt int64, err error) {
	return GetMpAccessToken("mp_mch")
}

func GetJsapiTicket() (jsapiTicket string, expireAt int64, err error) {
	accessToken, _, err := GetOffiaccountAccessToken()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	jsapiTicketKey := wechatkeys.NewWechat().JsapiTicketKey()
	jsapiTicketResult, err := fit.RDB.HGetAll(context.Background(), jsapiTicketKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	if len(jsapiTicketResult) > 0 {
		expire, err := strconv.ParseInt(jsapiTicketResult["expire"], 10, 64)
		if err != nil {
			flog.Error("", zap.Error(err))
			_, err2 := fit.RDB.Del(context.Background(), jsapiTicketKey).Result()
			if err2 != nil {
				flog.Error("", zap.Error(err))
			}

			return "", 0, err
		}

		return jsapiTicketResult["token"], expire, nil
	}

	response, err := new(fit.HttpUtil).GET(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/ticket/getticket?access_token=%s&type=jsapi", accessToken), nil).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	var results map[string]interface{}
	err = json.Unmarshal(response, &results)
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	errCodeSource, ok := results["errcode"]
	if ok {
		errCode, ok := errCodeSource.(float64)
		if !ok {
			return "", 0, errors.New(fmt.Sprintf("服务异常,%s", results["errmsg"]))
		}

		if errCode != 0 {
			switch errCode {
			case 40163:
				return "", 0, errors.New("code已被使用")
			case 40029:
				return "", 0, errors.New("无效的code")
			}
		}
	}

	ticketSource, ok := results["ticket"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	ticket, ok := ticketSource.(string)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	expiresInSource, ok := results["expires_in"]
	if !ok {
		return "", 0, errors.New("服务异常,参数不存在")
	}

	expiresIn, ok := expiresInSource.(float64)
	if !ok {
		flog.Error("服务异常,参数解析失败", zap.Any("result", results))
		return "", 0, errors.New("服务异常,参数解析失败")
	}

	timestamp := carbon.Now().AddSeconds(int(expiresIn)).Timestamp()
	_, err = fit.RDB.HSet(context.Background(), jsapiTicketKey, "expire", timestamp, "token", ticket).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", 0, err
	}

	_, err = fit.RDB.Expire(context.Background(), jsapiTicketKey, time.Second*time.Duration(expiresIn)).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		_, err2 := fit.RDB.Del(context.Background(), jsapiTicketKey).Result()
		if err2 != nil {
			flog.Error("", zap.Error(err))
		}

		return "", 0, err
	}

	return ticket, timestamp, nil
}
