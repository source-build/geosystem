package idgen

import (
	"sourcebuild.cn/code/microservices/internal/gen"
)

func GenerateTenantAccountRecordNo() uint64 {
	return gen.NewID(122)
}
