package userlogic

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
	"sourcebuild.cn/code/microservices/user/api/internal/config"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

// Logout 退出登录
func (l *UserLogic) Logout(platformId string, c *gin.Context) (any, error) {
	authStr := c.Request.Header.Get("Authorization")
	if authStr == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "缺少登录凭证")
	}

	jwtStr := strings.TrimPrefix(authStr, "Bearer ")

	jwtContent, err := jwt.ParseWithClaims(jwtStr, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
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
		return fres.ClientErrResp(fres.StatusClientErr, "无效的凭证")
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

	infoRedisKey := strings.Join([]string{"USER", "LI", userId, envType}, ":")
	authRedisKey := strings.Join([]string{"USER", "LA", userId, envType}, ":")

	if viper.GetBool("service.singleDeviceOnline") {
		l.Svc.Redis.Del(l.Ctx, infoRedisKey, authRedisKey)
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	l.Svc.Redis.Del(l.Ctx, authRedisKey, infoRedisKey)

	loginlogic.ClearInactiveLoginToken(l.Svc.Redis, l.Ctx, userId, biztype.UserLoginEnvType(envType))

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
