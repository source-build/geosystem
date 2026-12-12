package rediskeys

import (
	"strings"

	"github.com/spf13/viper"
)

type AccountBinding struct {
	namespace string
	root      string
	dir       string
}

func NewAccountBinding() *AccountBinding {
	return &AccountBinding{namespace: namespace, root: strings.ToUpper(viper.GetString("service.name")), dir: "AB"}
}

func (p AccountBinding) join(parts ...string) string {
	var b strings.Builder
	b.Grow(64)
	b.WriteString(p.namespace)
	b.WriteByte(':')
	b.WriteString(p.root)
	b.WriteByte(':')
	b.WriteString(p.dir)
	for _, part := range parts {
		b.WriteByte(':')
		b.WriteString(part)
	}
	return b.String()
}

func (p AccountBinding) PhoneBindCaptcha(phone string) string {
	return p.join("P_C", phone)
}

func (p AccountBinding) PhoneSignUpBindCaptcha(wxOpenid string) string {
	return p.join("S_U_B_C", wxOpenid)
}
