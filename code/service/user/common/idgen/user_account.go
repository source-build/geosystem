package idgen

import (
	"sourcebuild.cn/code/microservices/internal/gen"
)

func GenerateUserAccountRecordNo() uint64 {
	return gen.NewID()
}
