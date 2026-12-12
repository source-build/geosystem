package remoteconfig

import (
	"fmt"
	"os"

	"sourcebuild.cn/code/microservices/internal/payment"
)

func InitWechatConfig() {
	key := fmt.Sprintf("/%s/config/wechat", os.Getenv("NAMESPACE"))
	wechatConfig := New("Wechat", key, func(c interface{}) error {
		return payment.InitOrUpdateWechatPayment()
	})
	if err := wechatConfig.Start(); err != nil {
		panic(fmt.Sprintf("Wechat config start failed: %v", err))
	}
}
