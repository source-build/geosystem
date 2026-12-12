package logic

import (
	"context"
	"strconv"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/common"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/rpc/config"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type RenewalLoginLogic struct {
	userpb.UnimplementedRenewalLoginServer
	svcCtx *svc.ServiceContext
}

func NewRenewalLoginLogic(svcCtx *svc.ServiceContext) *RenewalLoginLogic {
	return &RenewalLoginLogic{svcCtx: svcCtx}
}

func (r RenewalLoginLogic) ReissueToken(ctx context.Context, request *userpb.ReissueTokenRequest) (*userpb.ReissueTokenResponse, error) {
	et := biztype.AbbrConvertUserLoginEnvType(request.EnvType)
	expire := time.Hour * 24 * 5
	token := common.CreateLoginToken(config.SensitiveDataAES, request.ExpireTime, et, request.UserId, request.PlatformId, request.TenantId)
	newToken := fit.MD5encryption(token)

	ul := rediskeys.NewUserLogin().UserLoginInfo(request.UserId, et)
	_, err := r.svcCtx.Redis.Expire(ctx, ul, expire).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	ua := rediskeys.NewUserLogin().UserLoginAuth(request.UserId, et)

	if request.OldToken != "" {
		pipe := r.svcCtx.Redis.Pipeline()

		pipe.HSet(ctx, ua, newToken, time.Now().Unix())
		pipe.HExpire(ctx, ua, expire, newToken)
		pipe.HDel(ctx, ua, request.OldToken)

		_, err = pipe.Exec(ctx)
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}

		hour := time.Now().Hour()
		if hour > 2 && hour < 5 {
			go r.clearInactiveLoginToken(request.UserId, et)
		}
	} else {
		_, err = r.svcCtx.Redis.Set(ctx, ua, newToken, expire).Result()
		if err != nil {
			flog.Error("", zap.Error(err))
			r.svcCtx.Redis.Del(ctx, ul)
			return nil, err
		}
	}

	return &userpb.ReissueTokenResponse{
		Token: token,
	}, nil
}

func (r RenewalLoginLogic) clearInactiveLoginToken(userId string, envType biztype.UserLoginEnvType) {
	k := rediskeys.NewUserLogin().UserLoginAuth(userId, envType)

	keys, err := r.svcCtx.Redis.HGetAll(context.Background(), k).Result()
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
			_, err = r.svcCtx.Redis.HDel(context.Background(), k, key).Result()
			if err != nil {
				flog.Error("", zap.Error(err))
			}
		}
	}
}
