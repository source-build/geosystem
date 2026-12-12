package loginlogic

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/conver"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/config"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/utils"
	"sourcebuild.cn/code/microservices/user/common"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type Args struct {
	C    *gin.Context
	Ctx  context.Context
	User models.User

	DeviceId   string
	DeviceName string

	TenantId string

	ExpireTime int64

	LoginMethod biztype.UserLoginMethod
	EnvType     biztype.UserLoginEnvType

	Svc *svc.ServiceContext
}

// LoginAfterSuccess 登录成功以后需要处理的
func LoginAfterSuccess(args Args) (string, error) {
	placeString := "未知"
	env.Then(env.Production, func() {
		if placeString, _ = utils.GetRemoteIpPlaceInfo(args.C); placeString == "" {
			placeString = "未知"
		}
	})

	token := common.CreateLoginToken(config.SensitiveDataAES, args.ExpireTime, args.EnvType, args.User.ID, args.User.PlatformID, args.TenantId)
	if token == "" {
		return "", errors.New("jwt Issuance failed")
	}

	tokenHash := fit.MD5encryption(token)

	var deviceManage models.LoginDeviceManage
	deviceManageTx, err := fit.HandleGormQueryErrorFromTx(fit.DB.Where("device_id = ? AND user_id = ?", args.DeviceId, args.User.ID).First(&deviceManage))
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", err
	}

	if deviceManageTx.RowsAffected == 0 {
		device := models.LoginDeviceManage{
			UserID:     args.User.ID,
			DeviceName: args.DeviceName,
			DeviceId:   args.DeviceId,
			LoginCount: 1,
		}
		if err = fit.DB.Create(&device).Error; err != nil {
			flog.Error("", zap.Error(err))
			return "", err
		}

		deviceManage = device
	} else {
		params := map[string]interface{}{
			"login_count": gorm.Expr("login_count + ?", 1),
		}
		err = fit.DB.Model(&deviceManage).Updates(params).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return "", err
		}
	}

	loginRecord := models.LoginRecord{
		Place:       placeString,
		Ip:          reqheader.RemoteIp(args.C),
		DeviceId:    deviceManage.ID,
		DeviceType:  args.EnvType,
		UserID:      args.User.ID,
		LoginMethod: args.LoginMethod,
	}
	err = fit.DB.Create(&loginRecord).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", err
	}

	userId := args.User.GetUserId()
	expire := time.Hour * 24 * 5

	rdb := args.Svc.Redis

	pipe := rdb.Pipeline()

	loginInfoCache := rediskeys.UserLoginInfoCache{
		LogId: loginRecord.ID,
		Ip:    reqheader.RemoteIp(args.C),
		Pid:   args.User.PlatformID,
		Uid:   args.User.ID,
		Tid:   args.TenantId,
		Ex:    args.ExpireTime,
	}
	ulKey := rediskeys.NewUserLogin().UserLoginInfo(userId, args.EnvType)
	pipe.HSet(context.Background(), ulKey, conver.StructToSlice(loginInfoCache, "json")...)
	pipe.Expire(context.Background(), ulKey, expire)

	lakKey := rediskeys.NewUserLogin().UserLoginAuth(userId, args.EnvType)
	if viper.GetBool("service.singleDeviceOnline") {
		_, err = pipe.Set(context.Background(), lakKey, tokenHash, expire).Result()
		if err != nil {
			flog.Error("", zap.Error(err))
			_, err1 := rdb.Del(context.Background(), ulKey).Result()
			if err1 != nil {
				flog.Error("", zap.Error(err1))
			}
			return "", err
		}
	} else {

		ClearInactiveLoginToken(args.Svc.Redis, args.Ctx, userId, args.EnvType)
		pipe.HSet(context.Background(), lakKey, tokenHash, time.Now().Unix())
		pipe.HExpire(context.Background(), lakKey, expire, tokenHash)
	}

	_, err = pipe.Exec(context.Background())
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", err
	}

	return token, nil
}

// ClearInactiveLoginToken 清理超过12小时未活跃的登录态
func ClearInactiveLoginToken(rdb redis.UniversalClient, ctx context.Context, userId string, envType biztype.UserLoginEnvType) {
	k := rediskeys.NewUserLogin().UserLoginAuth(userId, envType)

	keys, err := rdb.HGetAll(ctx, k).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return
	}

	for key, loginTime := range keys {
		loginTimeInt, err := strconv.ParseInt(loginTime, 10, 64)
		if err != nil {
			flog.Error("", zap.Error(err))
			continue
		}

		if time.Since(time.Unix(loginTimeInt, 0)) > time.Hour*12 {
			_, err = rdb.HDel(ctx, k, key).Result()
			if err != nil {
				flog.Error("", zap.Error(err))
			}
		}
	}
}

// ClearSameTypeDeviceLoginToken 清除用户某个登录环境下的登录态(仅支持同端单设备在线方案)
func ClearSameTypeDeviceLoginToken(rdb redis.UniversalClient, ctx context.Context, userId interface{}, envType biztype.UserLoginEnvType) {
	if !viper.GetBool("service.singleDeviceOnline") {
		return
	}

	ul := rediskeys.NewUserLogin()

	ulKey := ul.UserLoginInfo(fmt.Sprintf("%v", userId), envType)
	uaKey := ul.UserLoginAuth(fmt.Sprintf("%v", userId), envType)

	_, err := rdb.Del(ctx, ulKey, uaKey).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
	}
}

// ClearAllDeviceLoginToken 清除用户所有登录环境的登录态
func ClearAllDeviceLoginToken(rdb redis.UniversalClient, ctx context.Context, userId interface{}) {
	ts := []biztype.UserLoginEnvType{
		biztype.UserEnvTypeTypeWeb,
		biztype.UserEnvTypeTypeH5,
		biztype.UserEnvTypeWeChatH5,
		biztype.UserEnvTypeWeChatMp,
	}
	var keys []string
	ul := rediskeys.NewUserLogin()
	for _, t := range ts {
		infoKey := ul.UserLoginInfo(fmt.Sprintf("%v", userId), t)
		authKey := ul.UserLoginAuth(fmt.Sprintf("%v", userId), t)
		keys = append(keys, infoKey, authKey)
	}

	_, err := rdb.Del(ctx, keys...).Result()
	if err != nil {
		flog.Error("批量清除用户登录态失败", zap.Error(err))
	}
}
