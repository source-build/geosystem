package mediaresources

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultURL = "https://ai.sourcebuild.cn/api"

var DefaultClient = &http.Client{
	Timeout:       55 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type Failure struct {
	Status  int
	Message string
}

func (f Failure) Error() string { return f.Message }

// Request 由基础版服务端请求主系统媒体资源。
func Request(ctx context.Context, client *http.Client, token, method, path, query, key string, body []byte) (json.RawMessage, error) {
	base := strings.TrimSpace(os.Getenv("MEDIA_RESOURCES_URL"))
	if base == "" {
		base = defaultURL
	}
	target, err := url.Parse(strings.TrimRight(base, "/") + "/geo/openapi/media-resources" + path)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return nil, Failure{503, "媒体资源服务地址无效"}
	}
	target.RawQuery = query
	req, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
	if err != nil {
		return nil, Failure{503, "媒体资源请求失败"}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	res, err := client.Do(req)
	if err != nil {
		return nil, Failure{502, "媒体资源服务暂不可用"}
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, (2<<20)+1))
	if err != nil || len(payload) > 2<<20 || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") || !json.Valid(payload) {
		return nil, Failure{502, "媒体资源服务暂不可用"}
	}
	if res.StatusCode == http.StatusServiceUnavailable {
		switch path {
		case "/catalog/categories", "/catalog/properties", "/catalog/xhs/categories":
			return nil, Failure{http.StatusServiceUnavailable, "媒体分类暂不可用"}
		}
	}
	if res.StatusCode >= 500 {
		switch path {
		case "/quotes":
			return nil, Failure{502, "媒体渠道报价暂不可用"}
		default:
			return nil, Failure{502, "媒体资源服务暂不可用"}
		}
	}
	if res.StatusCode >= 300 {
		var remoteError struct {
			Message string `json:"message"`
			ErrMsg  string `json:"err_msg"`
		}
		if err := json.Unmarshal(payload, &remoteError); err != nil {
			return nil, Failure{502, "媒体资源服务暂不可用"}
		}
		message := remoteError.Message
		if message == "" {
			message = remoteError.ErrMsg
		}
		if message == "" {
			return nil, Failure{502, "媒体资源服务暂不可用"}
		}
		return nil, Failure{res.StatusCode, message}
	}
	return json.RawMessage(payload), nil
}
