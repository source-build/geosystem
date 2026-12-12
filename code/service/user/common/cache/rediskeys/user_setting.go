package rediskeys

import (
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type US struct {
	namespace string
	root      string
}

func NewUS() *US {
	return &US{namespace: namespace, root: strings.ToUpper(viper.GetString("service.name"))}
}

func (u US) join(parts ...string) string {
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

func (u US) Key(userId uint) string {
	return u.join("US", strconv.Itoa(int(userId)))
}
