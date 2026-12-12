package rediskeys

import (
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type UserAuthorisationInfo struct {
	namespace string
	root      string
	dir       string
}

func NewUserAuthorisationInfo() *UserAuthorisationInfo {
	return &UserAuthorisationInfo{namespace: namespace, root: strings.ToUpper(viper.GetString("service.name")), dir: "AUTH"}
}

func (p UserAuthorisationInfo) join(parts ...string) string {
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

func (p UserAuthorisationInfo) InfoKey(userID uint) string {
	return p.join("INFO", strconv.FormatUint(uint64(userID), 10))
}
