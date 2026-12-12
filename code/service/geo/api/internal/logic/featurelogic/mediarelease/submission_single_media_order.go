package mediarelease

import (
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
	"sourcebuild.cn/code/microservices/geo/models"
)

type SubmissionSingleMediaOrderLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// SubmissionSingleMediaOrderList 查询单条媒体投稿订单列表
func (l *SubmissionSingleMediaOrderLogic) SubmissionSingleMediaOrderList(req modulereq.QuerySubmissionSingleMediaOrderListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Table(fmt.Sprintf("%s AS o", dbtable.Postgres(models.SubmissionSingleMediaOrder{}.TableName()))).
			Where("o.tenant_id = ? AND o.user_id = ? AND o.deleted_at IS NULL", l.TenantId, l.UserId)
		if req.OrderNo != nil {
			q = q.Where("o.order_no = ?", *req.OrderNo)
		}
		if req.MediaID != nil {
			q = q.Where("o.media_id = ?", *req.MediaID)
		}
		if req.Status != nil {
			q = q.Where("o.status = ?", *req.Status)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count submission_single_media_order failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(buildQuery().
		Joins(fmt.Sprintf("LEFT JOIN %s AS m ON m.id = o.media_id AND m.tenant_id = o.tenant_id AND m.deleted_at IS NULL", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
		Select(fmt.Sprintf(`o.id, o.created_at, o.updated_at, o.order_no, o.tenant_id, o.user_id, o.claim_user_id, o.claim_at, o.media_id, o.power, o.article_count, o.published_article_count, o.remark, o.status, m.name AS media_name, m.logo_url AS media_logo_url, m.site_url AS media_site_url, m.case_url AS media_case_url, COALESCE((SELECT json_agg(jsonb_strip_nulls(to_jsonb(i) || jsonb_build_object('article_title', a.title)) ORDER BY i.id) FROM %s i LEFT JOIN %s a ON a.id = i.article_id AND a.tenant_id = i.tenant_id AND a.deleted_at IS NULL WHERE i.order_id = o.id AND i.deleted_at IS NULL), '[]'::json) AS items`, dbtable.Postgres(models.SubmissionSingleMediaOrderItem{}.TableName()), dbtable.Postgres(models.Article{}.TableName()))).
		Order("o.id DESC").
		Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query submission_single_media_order list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]any{}
	}

	for i := range rows {
		if b, ok := rows[i]["items"].([]byte); ok {
			rows[i]["items"] = json.RawMessage(b)
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}
