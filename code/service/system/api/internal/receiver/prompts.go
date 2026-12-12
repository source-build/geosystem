package receiver

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func FetchMainPrompts(ctx context.Context, config *MainStationConfig) (map[string]interface{}, error) {
	endpoint := config.MainAPIEndpoint + "/system/openapi/config/prompts"
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := NewPinnedClient(requestCtx, endpoint)
	if err != nil {
		return nil, err
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint+"?key_id="+url.QueryEscape(config.KeyID), nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("主站接口返回 HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		return nil, errors.New("主站提示词回执过大或读取失败")
	}
	var result struct {
		Code   *int `json:"code"`
		Result struct {
			KeyID         string `json:"key_id"`
			Timestamp     int64  `json:"timestamp"`
			PayloadBase64 string `json:"payload_base64"`
			Signature     string `json:"signature"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Code == nil || *result.Code != 0 || result.Result.KeyID != config.KeyID {
		return nil, errors.New("主站提示词回执无效")
	}
	proof := result.Result
	if proof.Timestamp < time.Now().Add(-5*time.Minute).Unix() || proof.Timestamp > time.Now().Add(5*time.Minute).Unix() || len(proof.PayloadBase64) == 0 || len(proof.PayloadBase64) > 700<<10 {
		return nil, errors.New("主站提示词回执已过期或配置无效")
	}
	payload, err := base64.StdEncoding.DecodeString(proof.PayloadBase64)
	if err != nil || len(payload) == 0 || len(payload) > 512<<10 {
		return nil, errors.New("主站提示词内容无效")
	}
	signature, err := base64.StdEncoding.DecodeString(proof.Signature)
	if err != nil {
		return nil, errors.New("主站提示词签名无效")
	}
	hash := sha256.Sum256(payload)
	canonical := strings.Join([]string{"prompt-sync-v1", proof.KeyID, strconv.FormatInt(proof.Timestamp, 10), hex.EncodeToString(hash[:])}, "\n")
	digest := sha256.Sum256([]byte(canonical))
	if err := rsa.VerifyPKCS1v15(config.PublicKey, crypto.SHA256, digest[:], signature); err != nil {
		return nil, errors.New("主站提示词签名校验失败")
	}
	var prompts map[string]json.RawMessage
	if err := json.Unmarshal(payload, &prompts); err != nil || len(prompts) == 0 {
		return nil, errors.New("主站提示词配置无效")
	}
	fields := make(map[string]interface{}, len(prompts))
	for key, value := range prompts {
		if len(value) == 0 || value[0] != '"' {
			return nil, errors.New("主站提示词配置无效")
		}
		var prompt string
		if err := json.Unmarshal(value, &prompt); err != nil {
			return nil, errors.New("主站提示词配置无效")
		}
		fields[key] = prompt
	}
	return fields, nil
}
