package logic

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/common"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type UserSettingLogic struct {
	userpb.UnimplementedUserSettingServer
	svcCtx *svc.ServiceContext
}

func NewUserSettingLogic(svcCtx *svc.ServiceContext) *UserSettingLogic {
	return &UserSettingLogic{svcCtx: svcCtx}
}

const userSettingCacheTTL = 2 * time.Hour

func (u *UserSettingLogic) GetUserSetting(ctx context.Context, req *userpb.GetUserSettingRequest) (*userpb.GetUserSettingResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	if req.Key == "" {
		return nil, errors.New("设置key不能为空")
	}

	settings, err := u.loadSettings(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	val, ok := settings[req.Key]
	if !ok {
		return &userpb.GetUserSettingResponse{Code: fres.StatusOK, Exists: false}, nil
	}

	return &userpb.GetUserSettingResponse{
		Code:   fres.StatusOK,
		Value:  val,
		Exists: true,
	}, nil
}

func (u *UserSettingLogic) GetAllUserSettings(ctx context.Context, req *userpb.GetAllUserSettingsRequest) (*userpb.GetAllUserSettingsResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}

	settings, err := u.loadSettings(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	var items []*userpb.UserSettingItem
	for k, v := range settings {
		if len(req.Fields) > 0 {
			found := false
			for _, f := range req.Fields {
				if k == f {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		items = append(items, &userpb.UserSettingItem{Key: k, Value: v})
	}

	return &userpb.GetAllUserSettingsResponse{
		Code:     fres.StatusOK,
		Settings: items,
	}, nil
}

func (u *UserSettingLogic) loadSettings(ctx context.Context, userId uint64) (map[string]string, error) {
	us := rediskeys.NewUS()
	cacheKey := us.Key(uint(userId))

	result, err := u.svcCtx.Redis.HGetAll(ctx, cacheKey).Result()
	if err != nil {
		flog.Error("[rpc] get user setting cache failed", zap.Error(err))
	}
	if len(result) > 0 {
		if _, ok := result["__empty"]; ok && len(result) == 1 {
			return map[string]string{}, nil
		}
		return result, nil
	}

	key := strconv.FormatUint(userId, 10)
	v, err, _ := common.SG.Do("user_setting:"+key, func() (interface{}, error) {
		cached, err := u.svcCtx.Redis.HGetAll(ctx, cacheKey).Result()
		if err == nil && len(cached) > 0 {
			if _, ok := cached["__empty"]; ok && len(cached) == 1 {
				return map[string]string{}, nil
			}
			return cached, nil
		}

		var setting models.UserSetting
		tx, dbErr := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Take(&setting, "user_id = ?", userId))
		if dbErr != nil {
			return nil, dbErr
		}
		if tx.RowsAffected == 0 {
			u.svcCtx.Redis.HSet(ctx, cacheKey, "__empty", "1")
			u.svcCtx.Redis.Expire(ctx, cacheKey, 5*time.Minute)
			return map[string]string{}, nil
		}

		data := map[string]interface{}{
			"ai_diagnose_max_concurrent": strconv.Itoa(int(setting.AIDiagnoseMaxConcurrent)),
		}

		if writeErr := u.svcCtx.Redis.HSet(ctx, cacheKey, data).Err(); writeErr != nil {
			flog.Error("[rpc] set user setting cache failed", zap.Error(writeErr))
		} else {
			u.svcCtx.Redis.Expire(ctx, cacheKey, userSettingCacheTTL)
		}

		result := make(map[string]string, len(data))
		for k, v := range data {
			result[k] = v.(string)
		}
		return result, nil
	})
	if err != nil {
		flog.Error("[rpc] load user setting failed", zap.Error(err))
		return nil, err
	}

	return v.(map[string]string), nil
}
