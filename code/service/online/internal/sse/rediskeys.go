package sse

import (
	"strings"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
)

func UserConnectionKey(userId string) string {
	return fit.StringSpliceTag(":", strings.ToUpper(viper.GetString("service.name")), "SSE", "UID", userId)
}

func OnlineUserListKey() string {
	return fit.StringSpliceTag(":", strings.ToUpper(viper.GetString("service.name")), "SSE", "UIDS")
}
