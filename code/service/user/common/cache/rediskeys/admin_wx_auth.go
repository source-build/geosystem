package rediskeys

import (
	"strings"

	"github.com/spf13/viper"
)

type AdminWxAuth struct {
	namespace string
	root      string
	dir       string
}

func NewAdminWxAuth() *AdminWxAuth {
	return &AdminWxAuth{namespace: namespace, root: strings.ToUpper(viper.GetString("service.name")), dir: "ADM_AUTH"}
}

func (p AdminWxAuth) join(parts ...string) string {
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

func (p AdminWxAuth) Bind(id string) string {
	return p.join("BIND", id)
}

func (p AdminWxAuth) TenantBind(id string) string {
	return p.join("TENANT_BIND", id)
}

func (p AdminWxAuth) RootConfirm(id string) string {
	return p.join("ROOT_CONFIRM", id)
}

func (p AdminWxAuth) IPFreeze(ip string) string {
	return p.join("IP_FREEZE", ip)
}
