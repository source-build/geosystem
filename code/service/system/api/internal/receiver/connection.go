package receiver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func CheckMainConfig(ctx context.Context, mainAPIEndpoint, keyID, publicKeyBase64 string) error {
	if err := ValidateAPIEndpoint(mainAPIEndpoint); err != nil {
		return err
	}
	endpoint := strings.TrimRight(mainAPIEndpoint, "/") + "/system/openapi/update/verify-config"
	body, err := json.Marshal(struct {
		KeyID           string `json:"key_id"`
		PublicKeyBase64 string `json:"public_key_base64"`
	}{KeyID: keyID, PublicKeyBase64: publicKeyBase64})
	if err != nil {
		return err
	}
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := NewPinnedClient(requestCtx, endpoint)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	var result struct {
		Code   *int   `json:"code"`
		ErrMsg string `json:"err_msg"`
		Result struct {
			Protocol string `json:"protocol"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&result); err != nil {
		return errors.New("主站配置校验回执无效")
	}
	if result.Code != nil && *result.Code != 0 && result.ErrMsg != "" {
		return errors.New(result.ErrMsg)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("主站接口返回 HTTP %d", response.StatusCode)
	}
	if result.Code == nil || *result.Code != 0 || result.Result.Protocol != "update-notification-v1" {
		return errors.New("主站配置校验回执无效")
	}
	return nil
}
