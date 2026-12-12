package remoteconfig

import (
	"fmt"
	"os"
)

func InitAlipayConfig() {
	key := fmt.Sprintf("/%s/config/alipay", os.Getenv("NAMESPACE"))

	err := New("Alipay", key).Start()
	if err != nil {
		panic(fmt.Sprintf("Alipay config start failed: %v", err))
	}
}
