package rediskeys

import (
	"strings"

	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type UserLoginInfoCache struct {
	LogId uint   `json:"logId"`
	Ip    string `json:"ip"`
	Pid   string `json:"pid"`
	Uid   uint   `json:"uid"`
	Tid   string `json:"tid,omitempty"`
	Ex    int64  `json:"ex,omitempty"`
}

type TenantInfoCache struct {
	Tid  string `json:"tid,omitempty"`
	Name string `json:"name,omitempty"`
	Ex   int64  `json:"ex,omitempty"`
}

const AdmLoginErrCountKey = "USER:CO_LOGIN_ERR:ID:"

type UserLogin struct {
	namespace string
	root      string
}

func NewUserLogin() *UserLogin {
	return &UserLogin{namespace: namespace, root: strings.ToUpper(viper.GetString("service.name"))}
}

func (u UserLogin) join(parts ...string) string {
	var b strings.Builder
	b.Grow(64)
	b.WriteString(u.namespace)
	b.WriteByte(':')
	b.WriteString(u.root)
	for _, p := range parts {
		b.WriteByte(':')
		b.WriteString(p)
	}
	return b.String()
}

func (u UserLogin) TenantLoginPasswordCount(tenantId, tenantAccount string) string {
	return u.join("T_L_P_C", tenantId, tenantAccount)
}

func (u UserLogin) TenantLoginIpLock(tenantId, ip, account string) string {
	return u.join("T_L_IP_LOCK", tenantId, ip, account)
}

func (u UserLogin) TenantLoginAccountLock(tenantId, account string) string {
	return u.join("T_L_ACC_LOCK", tenantId, account)
}

func (u UserLogin) CaptchaChallenge(purpose, challengeID string) string {
	return u.join("CAPTCHA", "CHALLENGE", purpose, challengeID)
}

func (u UserLogin) CaptchaToken(purpose, tokenHash string) string {
	return u.join("CAPTCHA", "TOKEN", purpose, tokenHash)
}

func (u UserLogin) CaptchaInitRate(purpose, ip string) string {
	return u.join("CAPTCHA", "INIT_RATE", purpose, ip)
}

func (u UserLogin) CaptchaInitCooldown(purpose, ip string) string {
	return u.join("CAPTCHA", "INIT_COOLDOWN", purpose, ip)
}

func (u UserLogin) TenantInfo(tenantId string) string {
	return u.join("TI", tenantId)
}

func (u UserLogin) WxQrCodeLogin(id string) string {
	return u.join("WX_QRCODE", id)
}

func (u UserLogin) UserLoginInfo(userId string, t biztype.UserLoginEnvType) string {
	return u.join("LI", userId, t.Abbr())
}

func (u UserLogin) UserLoginAuth(userId string, t biztype.UserLoginEnvType) string {
	return u.join("LA", userId, t.Abbr())
}
