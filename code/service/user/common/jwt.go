package common

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type JwtOptions struct {
	jwt.RegisteredClaims
	Tid  string `json:"tid,omitempty"`
	Aexp int64  `json:"aexp,omitempty"`
}

func CreateLoginToken(aesKey string, expireTime int64, envType biztype.UserLoginEnvType, userId, platformId interface{}, tenantId ...string) string {
	var tid string

	key := fmt.Sprintf("%s-%v-%v", envType.Abbr(), userId, platformId)
	if len(tenantId) > 0 && tenantId[0] != "" {
		key += "-" + tenantId[0]
		tid = tenantId[0]
	}

	cipher, err := cryptoutil.NewAESCipher(aesKey)
	if err != nil {
		flog.Error("", zap.Error(err))
		return ""
	}

	toBase64, err := cipher.CBCEncryptToBase64([]byte(key))
	if err != nil {
		flog.Error("", zap.Error(err))
		return ""
	}

	claims := JwtOptions{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(viper.GetInt("jwt.expiresAt")))),
			ID:        toBase64,
		},
		Tid: tid,
	}
	if expireTime > 0 {
		claims.Aexp = expireTime
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := t.SignedString([]byte(viper.GetString("jwt.signing")))
	if err != nil {
		flog.Error("", zap.Error(err))
		return ""
	}

	return token
}
