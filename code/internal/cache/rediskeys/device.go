package rediskeys

import (
	"strings"

	"github.com/source-build/go-fit"
)

func DeviceRegistryKey(serviceName string) string {
	return fit.StringSpliceTag(":", Namespace, strings.ToUpper(serviceName), "DEVICE", "REG")
}

func DeviceOnlineKey(serviceName string) string {
	return fit.StringSpliceTag(":", Namespace, strings.ToUpper(serviceName), "CONN", "DEVICES")
}
