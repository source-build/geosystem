package userlogic

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
	"sourcebuild.cn/code/microservices/user/api/internal/config"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/userreq"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserLogic struct {
	DB  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

// UpdateUserInfo 更新用户信息
func (l *UserLogic) UpdateUserInfo(request userreq.UpdateUserInfoRequest, userId uint) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&user, userId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "找不到用户信息")
	}

	if request.Nickname != "" {
		user.NickName = request.Nickname
	}

	if request.Avatar != "" {
		user.Avatar = request.Avatar
	}

	err = l.DB.Updates(&user).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UploadUserAvatar 上传用户头像
func (l *UserLogic) UploadUserAvatar(c *gin.Context, userId uint) (any, error) {
	return fres.ClientErrResp(fres.StatusClientErr, "暂不支持上传头像")
}

// UploadUserAvatarByUrl 上传用户头像，通过网络URL
func (l *UserLogic) UploadUserAvatarByUrl(request userreq.UploadUserAvatarByUrlRequest, userId uint) (any, error) {
	return fres.ClientErrResp(fres.StatusClientErr, "暂不支持上传头像")
}

// DeleteUserJwt 删除用户Jwt
func (l *UserLogic) DeleteUserJwt(platformId string, request userreq.DeleteUserJwtRequest) (any, error) {
	if viper.GetBool("service.singleDeviceOnline") {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	jwtContent, err := jwt.ParseWithClaims(request.Jwt, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(viper.GetString("jwt.signing")), nil
	})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的登录凭证")
	}

	claims, ok := jwtContent.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的登录凭证")
	}

	cipher, err := cryptoutil.NewAESCipher(config.SensitiveDataAES)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	idContent, err := cipher.CBCDecryptFromBase64(claims.ID)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的登录凭证")
	}

	content := strings.Split(string(idContent), "-")
	if len(content) < 3 {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的令牌")
	}

	if content[2] != platformId {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的令牌")
	}

	envType := content[0]
	userId := content[1]

	authRedisKey := strings.Join([]string{"USER", "LA", userId, envType}, ":")

	l.Svc.Redis.HDel(l.Ctx, authRedisKey, fit.MD5encryption(request.Jwt))

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// GetUserAllAuth 获取用户所有授权
func (l *UserLogic) GetUserAllAuth(userId uint) (any, error) {
	var auths []map[string]interface{}
	authsTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Model(&models.UserAuth{}).Select("identifier,identity_type").Where("user_id = ?", userId).Find(&auths))
	if err != nil {
		flog.Error("查询用户授权失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	if authsTx.RowsAffected == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
		}, nil
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: auths,
	}, nil
}
