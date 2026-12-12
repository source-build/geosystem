package logic

import (
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type UpdateNotificationConfigLogic struct {
	PG *gorm.DB
}

// Verify 校验客户通知配置
func (l *UpdateNotificationConfigLogic) Verify(req types.VerifyUpdateNotificationConfigRequest) (any, error) {
	keyID := strings.TrimSpace(req.KeyID)
	encoded := strings.TrimSpace(req.PublicKeyBase64)
	if keyID == "" || len(keyID) > 64 || len(encoded) > 11000 {
		return fres.ClientErrResp(fres.StatusClientErr, "签名配置无效")
	}
	publicPEM, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(publicPEM) > 8192 {
		return fres.ClientErrResp(fres.StatusClientErr, "公钥格式无效")
	}
	block, rest := pem.Decode(publicPEM)
	if block == nil || block.Type != "PUBLIC KEY" || len(strings.TrimSpace(string(rest))) != 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "公钥格式无效")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "公钥格式无效")
	}
	public, ok := parsed.(*rsa.PublicKey)
	if !ok || public.Size() < 256 {
		return fres.ClientErrResp(fres.StatusClientErr, "公钥格式无效")
	}

	var customer models.Customer
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, key_id, public_key, enabled").Where("key_id = ?", keyID).First(&customer))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "校验通知配置失败", err)
	}
	stored, _ := pem.Decode([]byte(customer.PublicKey))
	if tx.RowsAffected == 0 || !customer.Enabled || stored == nil || stored.Type != "PUBLIC KEY" || !bytes.Equal(stored.Bytes, block.Bytes) {
		return fres.ClientErrResp(fres.StatusClientErr, "签名密钥 ID 与公钥不匹配或客户未启用")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "通知配置校验通过", Result: fit.H{"protocol": "update-notification-v1"}}, nil
}
