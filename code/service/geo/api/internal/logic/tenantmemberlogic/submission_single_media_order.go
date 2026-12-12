package tenantmemberlogic

import (
	"context"
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/funcutil"
)

type SubmissionSingleMediaOrderLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
	UserId   uint
}

// SubmissionSingleMediaOrderList 查询本租户投稿订单列表
func (l *SubmissionSingleMediaOrderLogic) SubmissionSingleMediaOrderList(req tenantmemberreq.QuerySubmissionSingleMediaOrderListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Table(fmt.Sprintf("%s AS o", dbtable.Postgres(models.SubmissionSingleMediaOrder{}.TableName()))).
			Where("o.tenant_id = ? AND o.deleted_at IS NULL", l.TenantId)
		if req.UserID != nil {
			q = q.Where("o.user_id = ?", *req.UserID)
		}
		if req.OrderNo != nil {
			q = q.Where("o.order_no = ?", *req.OrderNo)
		}
		if req.MediaID != nil {
			q = q.Where("o.media_id = ?", *req.MediaID)
		}
		if req.Status != nil {
			q = q.Where("o.status = ?", *req.Status)
		}
		if req.Mine != nil && *req.Mine {
			q = q.Where("o.claim_user_id = ?", l.UserId)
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
		Select(fmt.Sprintf(`o.id, o.created_at, o.updated_at, o.order_no, o.tenant_id, o.user_id, o.claim_user_id, o.claim_at, o.media_id, o.power, o.article_count, o.published_article_count, o.remark, o.status, m.name AS media_name, m.logo_url AS media_logo_url, m.site_url AS media_site_url, m.case_url AS media_case_url, m.publish_duration AS media_publish_duration, m.publish_rate AS media_publish_rate, COALESCE((SELECT json_agg(jsonb_strip_nulls(to_jsonb(i) || jsonb_build_object('article_title', a.title)) ORDER BY i.id) FROM %s i LEFT JOIN %s a ON a.id = i.article_id AND a.tenant_id = i.tenant_id AND a.deleted_at IS NULL WHERE i.order_id = o.id AND i.deleted_at IS NULL), '[]'::json) AS items`, dbtable.Postgres(models.SubmissionSingleMediaOrderItem{}.TableName()), dbtable.Postgres(models.Article{}.TableName()))).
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

	fillClaimUser(l.Ctx, rows)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// ClaimSubmissionSingleMediaOrder 认领投稿订单
func (l *SubmissionSingleMediaOrderLogic) ClaimSubmissionSingleMediaOrder(id uint) (any, error) {
	var order models.SubmissionSingleMediaOrder
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Select("id, status").First(&order))
	if err != nil {
		flog.Error("query submission_single_media_order for claim failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "订单不存在")
	}
	if order.Status != bizstatus.SubmissionSingleMediaOrderStatusPendingClaim {
		return fres.ClientErrResp(fres.StatusClientErr, "仅待认领状态的订单可认领")
	}

	now := time.Now()
	result := l.PG.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND status = ?", id, bizstatus.SubmissionSingleMediaOrderStatusPendingClaim).
		Updates(map[string]interface{}{
			"claim_user_id": l.UserId,
			"claim_at":      now,
			"status":        bizstatus.SubmissionSingleMediaOrderStatusProcessing,
		})
	if result.Error != nil {
		flog.Error("claim submission_single_media_order failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "认领失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "订单已被认领")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "认领成功",
		Result: fit.H{
			"claim_user_id": l.UserId,
			"claim_at":      now,
			"status":        bizstatus.SubmissionSingleMediaOrderStatusProcessing,
		},
	}, nil
}

// PublishSubmissionSingleMediaOrderItem 发稿单条媒体投稿订单明细
func (l *SubmissionSingleMediaOrderLogic) PublishSubmissionSingleMediaOrderItem(req tenantmemberreq.PublishSubmissionSingleMediaOrderItemRequest) (any, error) {
	var item models.SubmissionSingleMediaOrderItem
	itemTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", req.ID).Select("id, order_id, power, status").First(&item))
	if err != nil {
		flog.Error("query submission_single_media_order_item for publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if itemTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "明细不存在")
	}

	if item.Status != bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing {
		return fres.ClientErrResp(fres.StatusClientErr, "该明细不可发稿")
	}

	var order models.SubmissionSingleMediaOrder
	orderTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", item.OrderID).Select("id, user_id, claim_user_id").First(&order))
	if err != nil {
		flog.Error("query submission_single_media_order for publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if orderTx.RowsAffected == 0 || order.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "仅认领人可发稿")
	}

	var accountClient userpb.UserAccountClient
	if item.Power > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
	}

	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.SubmissionSingleMediaOrderItem{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND status = ?", item.ID, bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
			Updates(map[string]interface{}{
				"publish_url":     req.PublishURL,
				"publish_account": funcutil.IfElse(req.PublishAccount == "", "{}", req.PublishAccount),
				"publish_user_id": l.UserId,
				"publish_time":    time.Now(),
				"status":          bizstatus.SubmissionSingleMediaOrderItemStatusPublished,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("明细已被发稿")
		}

		if err := tx.Model(&models.SubmissionSingleMediaOrder{}).Where("id = ?", item.OrderID).Update("published_article_count", gorm.Expr("published_article_count + 1")).Error; err != nil {
			return err
		}

		var pending int64
		if err := tx.Model(&models.SubmissionSingleMediaOrderItem{}).
			Where("order_id = ? AND status NOT IN ?", item.OrderID, []int{
				int(bizstatus.SubmissionSingleMediaOrderItemStatusPublished),
				int(bizstatus.SubmissionSingleMediaOrderItemStatusRefunded),
			}).
			Count(&pending).Error; err != nil {
			return err
		}
		if pending == 0 {
			if err := tx.Model(&models.SubmissionSingleMediaOrder{}).Where("id = ?", item.OrderID).Updates(map[string]interface{}{
				"complete_at": time.Now(),
				"status":      bizstatus.SubmissionSingleMediaOrderStatusCompleted,
			}).Error; err != nil {
				return err
			}
		}

		if item.Power > 0 {
			deductResp, err := accountClient.DeductFrozen(accountscope.FeatureReservation(l.Ctx, strconv.FormatUint(uint64(item.OrderID), 10)), &userpb.PreDeductRequest{
				UserId:  uint64(order.UserID),
				Amount:  item.Power,
				Subject: fmt.Sprintf("媒体投稿发稿-明细#%d", item.ID),
				BizType: "submission_single_media_order",
				BizId:   strconv.FormatUint(uint64(item.ID), 10),
			})
			if err != nil {
				return fmt.Errorf("划扣算力失败: %w", err)
			}
			if deductResp.Code != fres.StatusOK {
				return fmt.Errorf("划扣算力失败 code=%d", deductResp.Code)
			}
		}

		return nil
	}); err != nil {
		flog.Error("publish submission_single_media_order_item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "发稿成功",
	}, nil
}

// RefundSubmissionSingleMediaOrder 全部退单
func (l *SubmissionSingleMediaOrderLogic) RefundSubmissionSingleMediaOrder(id uint, remark string) (any, error) {
	var order models.SubmissionSingleMediaOrder
	orderTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Select("id, user_id, claim_user_id, power, status").First(&order))
	if err != nil {
		flog.Error("query submission_single_media_order for refund failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if orderTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "订单不存在")
	}
	if order.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "仅认领人可退单")
	}
	if order.Status != bizstatus.SubmissionSingleMediaOrderStatusProcessing {
		return fres.ClientErrResp(fres.StatusClientErr, "仅处理中的订单可退单")
	}

	var notPending int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrderItem{}).
		Where("order_id = ? AND status != ?", id, bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
		Count(&notPending).Error); err != nil {
		flog.Error("count submission_single_media_order_item for refund failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if notPending > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "存在已发稿或已退单的明细,无法全部退单")
	}

	var accountClient userpb.UserAccountClient
	if order.Power > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
	}

	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.SubmissionSingleMediaOrderItem{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("order_id = ? AND status = ?", id, bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
			Update("status", bizstatus.SubmissionSingleMediaOrderItemStatusRefunded).Error; err != nil {
			return err
		}

		orderRes := tx.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND status = ?", id, bizstatus.SubmissionSingleMediaOrderStatusProcessing).
			Updates(map[string]interface{}{
				"status": bizstatus.SubmissionSingleMediaOrderStatusRefunded,
				"remark": remark,
			})
		if orderRes.Error != nil {
			return orderRes.Error
		}
		if orderRes.RowsAffected == 0 {
			return fmt.Errorf("订单状态已变更")
		}

		if order.Power > 0 {
			refundResp, err := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(order.UserID),
				Amount:  order.Power,
				Subject: fmt.Sprintf("媒体投稿全部退单-订单#%d", id),
				BizType: "submission_single_media_order",
				BizId:   strconv.FormatUint(uint64(id), 10),
			})
			if err != nil {
				return fmt.Errorf("退回算力失败: %w", err)
			}
			if refundResp.Code != fres.StatusOK {
				return fmt.Errorf("退回算力失败 code=%d", refundResp.Code)
			}
		}

		return nil
	}); err != nil {
		flog.Error("refund submission_single_media_order failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "退单失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "退单成功",
	}, nil
}

// RefundSubmissionSingleMediaOrderItem 单篇退单
func (l *SubmissionSingleMediaOrderLogic) RefundSubmissionSingleMediaOrderItem(req tenantmemberreq.RefundSubmissionSingleMediaOrderItemRequest) (any, error) {
	var item models.SubmissionSingleMediaOrderItem
	itemTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", req.ID).Select("id, order_id, user_id, power, status").First(&item))
	if err != nil {
		flog.Error("query submission_single_media_order_item for refund failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if itemTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "明细不存在")
	}
	if item.Status != bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing {
		return fres.ClientErrResp(fres.StatusClientErr, "该明细不可退单")
	}

	var order models.SubmissionSingleMediaOrder
	orderTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", item.OrderID).Select("id, claim_user_id, status").First(&order))
	if err != nil {
		flog.Error("query submission_single_media_order for refund failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if orderTx.RowsAffected == 0 || order.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "仅认领人可退单")
	}
	if order.Status != bizstatus.SubmissionSingleMediaOrderStatusProcessing {
		return fres.ClientErrResp(fres.StatusClientErr, "仅处理中的订单可退单")
	}

	var accountClient userpb.UserAccountClient
	if item.Power > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
	}

	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		itemRes := tx.Model(&models.SubmissionSingleMediaOrderItem{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND status = ?", item.ID, bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
			Updates(map[string]interface{}{
				"status":        bizstatus.SubmissionSingleMediaOrderItemStatusRefunded,
				"refund_remark": req.RefundRemark,
			})
		if itemRes.Error != nil {
			return itemRes.Error
		}
		if itemRes.RowsAffected == 0 {
			return fmt.Errorf("明细状态已变更")
		}

		if item.Power > 0 {
			refundResp, err := accountClient.ReturnPreDeduct(accountscope.FeatureReservation(l.Ctx, strconv.FormatUint(uint64(item.OrderID), 10)), &userpb.PreDeductRequest{
				UserId:  uint64(item.UserID),
				Amount:  item.Power,
				Subject: fmt.Sprintf("媒体投稿单篇退单-明细#%d", item.ID),
				BizType: "submission_single_media_order",
				BizId:   strconv.FormatUint(uint64(item.ID), 10),
			})
			if err != nil {
				return fmt.Errorf("退回算力失败: %w", err)
			}
			if refundResp.Code != fres.StatusOK {
				return fmt.Errorf("退回算力失败 code=%d", refundResp.Code)
			}
		}

		var pending int64
		if err := tx.Model(&models.SubmissionSingleMediaOrderItem{}).
			Where("order_id = ? AND status = ?", item.OrderID, bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
			Count(&pending).Error; err != nil {
			return err
		}
		if pending == 0 {
			var published int64
			if err := tx.Model(&models.SubmissionSingleMediaOrderItem{}).
				Where("order_id = ? AND status = ?", item.OrderID, bizstatus.SubmissionSingleMediaOrderItemStatusPublished).
				Count(&published).Error; err != nil {
				return err
			}
			if published > 0 {
				if err := tx.Model(&models.SubmissionSingleMediaOrder{}).Where("id = ?", item.OrderID).Updates(map[string]interface{}{
					"status":      bizstatus.SubmissionSingleMediaOrderStatusCompleted,
					"complete_at": time.Now(),
				}).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Model(&models.SubmissionSingleMediaOrder{}).
					Where("id = ?", item.OrderID).
					Update("status", bizstatus.SubmissionSingleMediaOrderStatusRefunded).Error; err != nil {
					return err
				}
			}
		}

		return nil
	}); err != nil {
		flog.Error("refund submission_single_media_order_item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "退单失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "退单成功",
	}, nil
}

// GetOrderSubmitter 查询下单用户信息
func (l *SubmissionSingleMediaOrderLogic) GetOrderSubmitter(id uint) (any, error) {
	var order models.SubmissionSingleMediaOrder
	orderTx, err := fit.HandleGormQueryErrorFromTx(
		l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Select("id, user_id, claim_user_id").First(&order),
	)
	if err != nil {
		flog.Error("query submission_single_media_order for submitter failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if orderTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "订单不存在")
	}
	if order.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "仅认领人可查询")
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	resp, err := userpb.NewUserInfoClient(conn).GetUserInfo(l.Ctx, &userpb.GetUserInfoRequest{
		UserIdOpt: &userpb.UserInfoIdRequest{Id: uint64(order.UserID)},
		Fields:    "nick_name,avatar,platform_id",
	})
	if err != nil {
		flog.Error("[rpc] get user info failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: json.RawMessage(resp.Result),
	}, nil
}

// CountSubmissionSingleMediaOrder 统计订单数量
func (l *SubmissionSingleMediaOrderLogic) CountSubmissionSingleMediaOrder() (any, error) {
	var pendingClaim int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("status = ?", bizstatus.SubmissionSingleMediaOrderStatusPendingClaim).Count(&pendingClaim).Error); err != nil {
		flog.Error("count pending claim order failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var myProcessing int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("claim_user_id = ? AND status = ?", l.UserId, bizstatus.SubmissionSingleMediaOrderStatusProcessing).Count(&myProcessing).Error); err != nil {
		flog.Error("count my processing order failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"pending_claim_count": pendingClaim,
			"my_processing_count": myProcessing,
		},
	}, nil
}

// SubmissionSingleMediaOrderPerformance 统计当前用户绩效
func (l *SubmissionSingleMediaOrderLogic) SubmissionSingleMediaOrderPerformance() (any, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := todayStart.AddDate(0, 0, -(weekday - 1))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	var pubStats struct {
		Today int64
		Week  int64
		Month int64
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrderItem{}).
		Scopes(scopes.WithTenant(l.TenantId)).
		Where("publish_user_id = ? AND status = ?", l.UserId, bizstatus.SubmissionSingleMediaOrderItemStatusPublished).
		Select("COUNT(*) FILTER (WHERE publish_time >= ?) AS today, COUNT(*) FILTER (WHERE publish_time >= ?) AS week, COUNT(*) FILTER (WHERE publish_time >= ?) AS month", todayStart, weekStart, monthStart).
		Scan(&pubStats).Error); err != nil {
		flog.Error("count published performance failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var claimStats struct {
		Today int64
		Week  int64
		Month int64
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrder{}).
		Scopes(scopes.WithTenant(l.TenantId)).
		Where("claim_user_id = ?", l.UserId).
		Select("COUNT(*) FILTER (WHERE claim_at >= ?) AS today, COUNT(*) FILTER (WHERE claim_at >= ?) AS week, COUNT(*) FILTER (WHERE claim_at >= ?) AS month", todayStart, weekStart, monthStart).
		Scan(&claimStats).Error); err != nil {
		flog.Error("count claimed performance failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var processingCount int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("claim_user_id = ? AND status = ?", l.UserId, bizstatus.SubmissionSingleMediaOrderStatusProcessing).Count(&processingCount).Error); err != nil {
		flog.Error("count my processing order failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var pendingPublishCount int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionSingleMediaOrderItem{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("status = ?", bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing).
		Where("order_id IN (?)", l.PG.Model(&models.SubmissionSingleMediaOrder{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("claim_user_id = ? AND status = ?", l.UserId, bizstatus.SubmissionSingleMediaOrderStatusProcessing).Select("id")).
		Count(&pendingPublishCount).Error); err != nil {
		flog.Error("count my pending publish item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"published":             fit.H{"today": pubStats.Today, "week": pubStats.Week, "month": pubStats.Month},
			"claimed":               fit.H{"today": claimStats.Today, "week": claimStats.Week, "month": claimStats.Month},
			"processing_count":      processingCount,
			"pending_publish_count": pendingPublishCount,
		},
	}, nil
}

func toUint64(v any) (uint64, bool) {
	switch n := v.(type) {
	case int64:
		return uint64(n), n > 0
	case float64:
		return uint64(n), n > 0
	case uint64:
		return n, n > 0
	case json.Number:
		i, err := n.Int64()
		return uint64(i), err == nil && i > 0
	}
	return 0, false
}

func fillClaimUser(ctx context.Context, rows []map[string]any) {
	seen := make(map[uint64]struct{})
	var ids []uint64
	for _, r := range rows {
		if uid, ok := toUint64(r["claim_user_id"]); ok {
			if _, exists := seen[uid]; !exists {
				seen[uid] = struct{}{}
				ids = append(ids, uid)
			}
		}
	}
	if len(ids) == 0 {
		return
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return
	}
	defer conn.Close()

	resp, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(ctx, &userpb.BatchGetUserInfoRequest{Ids: ids, Fields: "id,nick_name,avatar"})
	if err != nil {
		flog.Error("[rpc] batch get user info failed", zap.Error(err))
		return
	}

	var users []map[string]any
	if err := json.Unmarshal(resp.Result, &users); err != nil {
		flog.Error("unmarshal batch user info failed", zap.Error(err))
		return
	}

	userMap := make(map[uint64]map[string]any, len(users))
	for _, u := range users {
		if uid, ok := toUint64(u["id"]); ok {
			userMap[uid] = map[string]any{
				"nick_name": u["nick_name"],
				"avatar":    u["avatar"],
			}
		}
	}
	for i, r := range rows {
		if uid, ok := toUint64(r["claim_user_id"]); ok {
			if info, exists := userMap[uid]; exists {
				rows[i]["claim_user"] = info
			}
		}
	}
}
