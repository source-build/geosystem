package payment

import (
	"fmt"
	"sync"

	"github.com/go-pay/gopay/wechat/v3"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
)

var (
	WechatClient  *wechat.ClientV3
	currentConfig struct {
		mchId            string
		serialNo         string
		apiV3Key         string
		privateKey       string
		publicKeyContent string
		authWay          string
		publicKeyId      string
	}
	configMu sync.Mutex
)

func InitOrUpdateWechatPayment() (err error) {
	newConfig := struct {
		mchId            string
		serialNo         string
		apiV3Key         string
		privateKey       string
		publicKeyContent string
		authWay          string
		publicKeyId      string
	}{
		mchId:            viper.GetString("wechat.mch_id"),
		serialNo:         viper.GetString("wechat.serial_no"),
		apiV3Key:         viper.GetString("wechat.api_v3_key"),
		privateKey:       viper.GetString("wechat.private_key"),
		authWay:          viper.GetString("wechat.auth_way"),
		publicKeyContent: viper.GetString("wechat.public_key_content"),
		publicKeyId:      viper.GetString("wechat.public_key_id"),
	}

	if newConfig.mchId == "" || newConfig.serialNo == "" || newConfig.apiV3Key == "" || newConfig.privateKey == "" {
		return fmt.Errorf("微信配置不完整: mchId=%s, serialNo=%s, apiV3Key=%s, privateKey=%s", newConfig.mchId, newConfig.serialNo, newConfig.apiV3Key, newConfig.privateKey)
	}

	if newConfig.authWay == "" {
		return fmt.Errorf("微信配置不完整: authWay 为空")
	}

	if newConfig.authWay == "public_key" && (newConfig.publicKeyContent == "" || newConfig.publicKeyId == "") {
		return fmt.Errorf("微信配置不完整: publicKeyContent=%s, publicKeyId=%s", newConfig.publicKeyContent, newConfig.publicKeyId)
	}

	configMu.Lock()
	if newConfig.mchId == currentConfig.mchId &&
		newConfig.serialNo == currentConfig.serialNo &&
		newConfig.apiV3Key == currentConfig.apiV3Key &&
		newConfig.privateKey == currentConfig.privateKey &&
		newConfig.authWay == currentConfig.authWay {
		configMu.Unlock()
		return nil
	}
	currentConfig = newConfig
	configMu.Unlock()

	client, err := wechat.NewClientV3(
		newConfig.mchId,
		newConfig.serialNo,
		newConfig.apiV3Key,
		newConfig.privateKey,
	)
	if err != nil {
		return fmt.Errorf("创建微信客户端失败: %v", err)
	}

	if newConfig.authWay == "platform" {
		flog.Info("微信支付配置更新，使用平台证书自动同步返回验签")
		if err = client.AutoVerifySign(true); err != nil {
			return err
		}
	}

	if newConfig.authWay == "public_key" {
		flog.Info("微信支付配置更新，使用公钥证书自动同步返回验签")
		if err = client.AutoVerifySignByPublicKey([]byte(newConfig.publicKeyContent), newConfig.publicKeyId); err != nil {
			return err
		}
	}

	WechatClient = client

	flog.Info("微信支付配置已更新")

	return nil
}
