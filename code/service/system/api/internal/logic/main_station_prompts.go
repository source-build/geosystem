package logic

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"go.etcd.io/etcd/client/v3"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/publisher"
	"sourcebuild.cn/code/microservices/system/models"
)

type MainStationPromptsLogic struct {
	Ctx  context.Context
	PG   *gorm.DB
	Etcd *clientv3.Client
}

// GetPrompts 读取并签名提示词配置
func (l *MainStationPromptsLogic) GetPrompts(keyID string) (any, error) {
	keyID = strings.TrimSpace(keyID)
	if keyID == "" || len(keyID) > 64 {
		return fres.ClientErrResp(fres.StatusClientErr, "签名密钥 ID 无效")
	}

	var customer models.Customer
	query, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, key_id, enabled, encrypted_private_key").Where("key_id = ?", keyID).First(&customer))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询客户失败", err)
	}
	if query.RowsAffected == 0 || !customer.Enabled {
		return fres.ClientErrResp(fres.StatusClientErr, "客户未登记或未启用")
	}

	ctx, cancel := context.WithTimeout(l.Ctx, 5*time.Second)
	defer cancel()
	result, err := l.Etcd.Get(ctx, fmt.Sprintf("/%s/config/prompts", os.Getenv("NAMESPACE")))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取主站提示词失败", err)
	}
	if len(result.Kvs) == 0 || len(result.Kvs[0].Value) == 0 || len(result.Kvs[0].Value) > 512<<10 {
		return fres.ClientErrResp(fres.StatusClientErr, "主站提示词未配置或内容过大")
	}
	var prompts map[string]json.RawMessage
	if err := json.Unmarshal(result.Kvs[0].Value, &prompts); err != nil || len(prompts) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "主站提示词配置无效")
	}
	for _, value := range prompts {
		if len(value) == 0 || value[0] != '"' {
			return fres.ClientErrResp(fres.StatusClientErr, "主站提示词配置无效")
		}
	}
	payload := result.Kvs[0].Value
	private, err := publisher.DecryptPrivateKey(customer.EncryptedPrivateKey)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "主站签名密钥不可用", err)
	}
	timestamp := time.Now().Unix()
	hash := sha256.Sum256(payload)
	canonical := strings.Join([]string{"prompt-sync-v1", keyID, strconv.FormatInt(timestamp, 10), hex.EncodeToString(hash[:])}, "\n")
	digest := sha256.Sum256([]byte(canonical))
	signature, err := rsa.SignPKCS1v15(rand.Reader, private, crypto.SHA256, digest[:])
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "主站签名失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"key_id": keyID, "timestamp": timestamp, "payload_base64": base64.StdEncoding.EncodeToString(payload), "signature": base64.StdEncoding.EncodeToString(signature),
	}}, nil
}
