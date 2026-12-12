package rediskeys

import (
	"os"
	"strings"
)

var Namespace = strings.ToUpper(os.Getenv("NAMESPACE"))
