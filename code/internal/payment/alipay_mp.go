package payment

import (
	"fmt"

	"github.com/go-pay/gopay/alipay/v3"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var AlipayMPClient *alipay.ClientV3

func InitAliPayMP() {
	if viper.GetString("alipay.mp.appid") == "" {
		panic("alipay mp appid is empty")
	}

	var mpStr string
	if viper.GetBool("alipay.mp.is_prod") {
		mpStr = "mp"
	} else {
		mpStr = "mp_sandbox"
	}

	prefixKey := fmt.Sprintf("alipay.%s", mpStr)

	client, err := alipay.NewClientV3(viper.GetString(prefixKey+".appid"), viper.GetString(prefixKey+".private_key"), viper.GetBool("alipay.mp.is_prod"))
	if err != nil {
		flog.Error("failed to initialize alipay mp client", zap.Error(err))
		panic(err)
	}

	err = client.SetCert([]byte(viper.GetString(prefixKey+".app_public_cert")), []byte(viper.GetString(prefixKey+".alipay_root_cert")), []byte(viper.GetString(prefixKey+".alipay_public_cert")))
	if err != nil {
		flog.Error("failed to initialize alipay mp client", zap.Error(err))
		panic(err)
	}

	AlipayMPClient = client
}
