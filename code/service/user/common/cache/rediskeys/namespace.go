package rediskeys

import (
	"os"
	"strings"
)

var namespace = strings.ToUpper(os.Getenv("NAMESPACE"))
