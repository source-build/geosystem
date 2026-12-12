package mediaresourcelogic

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	req "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
)

type OrderSnapshot struct {
	ArticleContent string   `json:"article_content,omitempty"`
	ReprintURL     string   `json:"reprint_url,omitempty"`
	Remark         string   `json:"remark,omitempty"`
	Images         []string `json:"images,omitempty"`
}

type OrderRow struct {
	OrderState        string     `json:"order_state,omitempty"`
	ProviderUpdatedAt *time.Time `json:"provider_updated_at,omitempty"`
	RefundedAt        *time.Time `json:"refunded_at,omitempty"`
	RefundPower       int64      `json:"refund_power,omitempty"`
	UrgeCount         int        `json:"urge_count"`
	LastUrgedAt       *time.Time `json:"last_urged_at,omitempty"`
	RefundApplyCount  int        `json:"refund_apply_count"`
	Actions           []string   `json:"actions"`
	PendingAction     string     `json:"pending_action,omitempty"`
	PublishedAt       *time.Time `json:"published_at,omitempty"`
	ID                string     `json:"id"`
	OrderNo           string     `json:"order_no"`
	Title             string     `json:"article_title"`
	Media             string     `json:"provider_media_name"`
	Category          int        `json:"provider_media_type"`
	Subtype           string     `json:"provider_media_subtype"`
	Mode              int        `json:"submission_mode"`
	Power             int64      `json:"power"`
	Status            int        `json:"status"`
	ProviderStatus    int        `json:"provider_status"`
	PublishURL        string     `json:"publish_url,omitempty"`
	CreatedAt         time.Time  `json:"created_at,omitzero"`
}

type upstreamOrder struct {
	UrgeCount        int        `json:"urge_count"`
	LastUrgedAt      *time.Time `json:"last_urged_at"`
	RefundApplyCount int        `json:"refund_apply_count"`
	ID               string     `json:"id"`
	Amount           int64      `json:"amount_fen"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	PublishedAt      *time.Time `json:"published_at"`
}

func (o OrderRow) withStatus(order upstreamOrder, providerStatus int, publishURL string) OrderRow {
	o.OrderState = order.Status
	o.UrgeCount, o.LastUrgedAt, o.RefundApplyCount = order.UrgeCount, order.LastUrgedAt, order.RefundApplyCount
	o.ID, o.OrderNo, o.Power, o.CreatedAt = order.ID, order.ID, order.Amount, order.CreatedAt
	if providerStatus != 0 {
		o.ProviderStatus = providerStatus
	}
	o.Status = map[string]int{"submitting": 1, "pending_confirmation": 2, "accepted": 2, "rejected": 7, "refunded": 7, "withdrawn": 8}[order.Status]
	if o.Status == 2 {
		if o.ProviderStatus == 3 || (o.ProviderStatus == 5 && o.PublishedAt != nil) {
			o.Status = 3
		}
		if o.Status == 3 && o.PublishedAt != nil && time.Since(*o.PublishedAt) >= 30*24*time.Hour {
			o.Status = 6
		}
		if o.ProviderStatus == 4 || o.PendingAction == "refund" {
			o.Status = 4
		}
	}
	if strings.HasPrefix(publishURL, "https://") || strings.HasPrefix(publishURL, "http://") {
		o.PublishURL = publishURL
	}
	return o
}

func (l MediaResourceLogic) Orders(ctx context.Context, tenant string, query req.OrderQuery) (any, error) {
	rows, err := l.Store.OrderRows(ctx, tenant)
	if err != nil {
		return nil, Failure{503, "无法读取媒体资源订单"}
	}
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	matches := make([]OrderRow, 0, len(rows))
	for _, row := range rows {
		date := row.CreatedAt.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02")
		if !strings.Contains(row.OrderNo, strings.TrimSpace(query.OrderNo)) ||
			(!strings.Contains(strings.ToLower(row.Title), keyword) && !strings.Contains(strings.ToLower(row.Media), keyword)) ||
			(query.Category != 0 && query.Category != row.Category) ||
			(query.Status != 0 && query.Status != row.Status) ||
			(query.Mode != 0 && query.Mode != row.Mode) ||
			(query.Start != "" && date < query.Start[:min(len(query.Start), 10)]) ||
			(query.End != "" && date > query.End[:min(len(query.End), 10)]) {
			continue
		}
		matches = append(matches, row)
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].CreatedAt.Equal(matches[j].CreatedAt) {
			return matches[i].ID > matches[j].ID
		}
		return matches[i].CreatedAt.After(matches[j].CreatedAt)
	})
	start := min((query.Page-1)*query.PageSize, len(matches))
	return map[string]any{"rows": matches[start:min(start+query.PageSize, len(matches))], "total": len(matches)}, nil
}

func (l MediaResourceLogic) OrderDetail(ctx context.Context, tenant, id string) (any, error) {
	payload, err := l.Forward(ctx, tenant, "GET", "/orders/"+id, "", "", nil)
	if err != nil {
		return nil, err
	}
	row, err := l.Store.OrderRow(ctx, tenant, id)
	if err != nil {
		return nil, Failure{503, "无法读取媒体资源订单"}
	}
	row, err = applyOrderStatus(row, payload)
	if err != nil {
		return nil, err
	}
	snapshot, err := l.Store.OrderSnapshot(ctx, tenant, id)
	if err != nil {
		return nil, Failure{503, "无法读取投稿快照"}
	}
	return struct {
		OrderRow
		OrderSnapshot
	}{row, snapshot}, nil
}

func applyOrderStatus(row OrderRow, payload json.RawMessage) (OrderRow, error) {
	var result struct {
		ProviderUpdatedAt *time.Time    `json:"provider_updated_at"`
		RefundedAt        *time.Time    `json:"refunded_at"`
		Order             upstreamOrder `json:"order"`
		ProviderStatus    int           `json:"channel_status"`
		PublishURL        string        `json:"publish_url"`
		Actions           []string      `json:"actions"`
		PendingAction     string        `json:"pending_action"`
	}
	if err := json.Unmarshal(payload, &result); err != nil || result.Order.ID != row.ID {
		return row, Failure{502, "订单详情响应无效"}
	}
	row.Actions, row.PendingAction, row.PublishedAt = result.Actions, result.PendingAction, result.Order.PublishedAt
	row.ProviderUpdatedAt, row.RefundedAt = result.ProviderUpdatedAt, result.RefundedAt
	if row.RefundedAt != nil {
		row.RefundPower = result.Order.Amount
	}
	return row.withStatus(result.Order, result.ProviderStatus, result.PublishURL), nil
}

// ApplyOrderAction 向主系统提交订单售后请求。
func (l MediaResourceLogic) ApplyOrderAction(ctx context.Context, tenant, id, action, reason string) (any, error) {
	body, err := json.Marshal(map[string]string{"reason": reason})
	if err != nil {
		return nil, err
	}
	payload, err := l.Forward(ctx, tenant, http.MethodPost, "/orders/"+id+"/"+action, "", "", body)
	if err != nil || action != "withdraw" {
		return payload, err
	}
	var result struct {
		Order *upstreamOrder `json:"order"`
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, Failure{502, "退单响应无效"}
	}
	if result.Order == nil {
		return payload, nil
	}
	row, err := l.Store.UpdateOrderStatus(ctx, tenant, id, payload)
	if err != nil {
		return nil, err
	}
	return row, nil
}
