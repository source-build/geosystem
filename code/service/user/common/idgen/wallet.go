package idgen

import (
	"sourcebuild.cn/code/microservices/internal/gen"
)

func GenerateUserWalletBillTradeNo() uint64 {
	return gen.NewID(110)
}
