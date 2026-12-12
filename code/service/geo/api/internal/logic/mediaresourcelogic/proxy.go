package mediaresourcelogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
)

type MediaResourceLogic struct {
	Store  PlatformStore
	Client *http.Client
}

type Failure = mediaresources.Failure

// Forward 使用平台 Token 转发，并隔离租户的订单和幂等键。
func (l MediaResourceLogic) Forward(ctx context.Context, tenant, method, path, query, key string, body []byte) (json.RawMessage, error) {
	if order, ok := strings.CutPrefix(path, "/orders/"); ok {
		id, _, _ := strings.Cut(order, "/")
		owned, err := l.Store.OwnsOrder(ctx, tenant, id)
		if err != nil {
			return nil, Failure{503, "无法读取媒体资源订单"}
		}
		if !owned {
			return nil, Failure{404, "订单不存在"}
		}
	}

	token, err := l.Store.Token(ctx)
	if err != nil {
		return nil, Failure{503, "无法读取媒体资源配置"}
	}
	if token == "" {
		return nil, Failure{503, "请联系平台管理员配置媒体资源 Token"}
	}
	submitting := method == http.MethodPost && path == "/orders"
	if submitting {
		key = strings.TrimSpace(key)
		if len(key) < 8 || len(key) > 100 {
			return nil, Failure{400, "投稿请求编号无效"}
		}
		digest := sha256.Sum256([]byte(tenant + "\x00" + key))
		key = hex.EncodeToString(digest[:])
	}
	upstreamBody := body
	if submitting {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			return nil, Failure{400, "投稿参数无效"}
		}
		for _, field := range []string{"display_media_name", "display_category_id", "display_media_type", "display_submission_mode"} {
			delete(fields, field)
		}
		upstreamBody, _ = json.Marshal(fields)
	}
	payload, err := mediaresources.Request(ctx, l.Client, token, method, path, query, key, upstreamBody)
	if err != nil || !submitting {
		return payload, err
	}
	var order upstreamOrder
	if err := json.Unmarshal(payload, &order); err != nil {
		return nil, Failure{502, "主系统未返回有效订单编号，请重试确认"}
	}
	id, err := uuid.Parse(order.ID)
	if err != nil || id == uuid.Nil {
		return nil, Failure{502, "主系统未返回有效订单编号，请重试确认"}
	}
	var metadata struct {
		Title    string `json:"title"`
		Media    string `json:"display_media_name"`
		Category int    `json:"display_category_id"`
		Subtype  string `json:"display_media_type"`
		Mode     int    `json:"display_submission_mode"`
	}
	_ = json.Unmarshal(body, &metadata)
	var manuscript struct {
		Content string `json:"content"`
		OrderSnapshot
	}
	if err := json.Unmarshal(body, &manuscript); err != nil {
		return nil, Failure{502, "无法保存投稿快照"}
	}
	manuscript.OrderSnapshot.ArticleContent = manuscript.Content
	row := OrderRow{Title: metadata.Title, Media: metadata.Media, Category: metadata.Category, Subtype: metadata.Subtype, Mode: metadata.Mode}
	if err := l.Store.RecordOrder(ctx, tenant, row.withStatus(order, 0, ""), manuscript.OrderSnapshot); err != nil {
		return nil, Failure{502, "订单记录暂未保存，请重试确认"}
	}
	return payload, nil
}
