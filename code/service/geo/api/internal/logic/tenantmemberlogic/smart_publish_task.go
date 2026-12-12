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
)

type SmartPublishTaskLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
	UserId   uint
}

// ActiveSmartPublishTaskList 查询可认领的智能发布任务(进行中+在周期内+有剩余预算+有未发文章)
func (l *SmartPublishTaskLogic) ActiveSmartPublishTaskList() (any, error) {
	l.sweepExpiredTasks(0)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table(fmt.Sprintf("%s AS t", dbtable.Postgres(models.SmartPublishTask{}.TableName()))).
		Where("t.tenant_id = ? AND t.deleted_at IS NULL AND t.status = ? AND t.start_time <= ? AND t.end_time >= ? AND t.spent_power < t.total_budget",
			l.TenantId, bizstatus.SmartPublishTaskStatusActive, now, now).
		Select(fmt.Sprintf(`t.*, (SELECT COUNT(*) FROM %s i WHERE i.task_id = t.id AND i.publish_time >= ? AND i.deleted_at IS NULL) AS today_published, (SELECT COUNT(*) FROM %s a WHERE a.article_class_id = t.article_class_id AND a.user_id = t.user_id AND a.tenant_id = t.tenant_id AND a.deleted_at IS NULL) AS article_pool_total, t.total_budget - t.spent_power AS remaining_budget`,
			dbtable.Postgres(models.SmartPublishTaskItem{}.TableName()), dbtable.Postgres(models.Article{}.TableName())), todayStart).
		Order("t.id DESC").Find(&rows).Error); err != nil {
		flog.Error("query active smart_publish_task failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	for i := range rows {
		tp, _ := toUint64(rows[i]["today_published"])
		dc, _ := toUint64(rows[i]["daily_count"])
		todo := int64(dc) - int64(tp)
		if todo < 0 {
			todo = 0
		}
		rows[i]["today_todo"] = todo
	}
	if rows == nil {
		rows = []map[string]any{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}

// MineSmartPublishTaskList 查询我认领过的智能发布任务(含今日指标+池规模+进度)
func (l *SmartPublishTaskLogic) MineSmartPublishTaskList() (any, error) {
	l.sweepExpiredTasks(0)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table(fmt.Sprintf("%s AS t", dbtable.Postgres(models.SmartPublishTask{}.TableName()))).
		Where("t.tenant_id = ? AND t.deleted_at IS NULL AND t.claim_user_id = ?",
			l.TenantId, l.UserId).
		Select(fmt.Sprintf(`t.*, (SELECT COUNT(*) FROM %s i WHERE i.task_id = t.id AND i.publish_time >= ? AND i.deleted_at IS NULL) AS today_published, (SELECT COUNT(*) FROM %s a WHERE a.article_class_id = t.article_class_id AND a.user_id = t.user_id AND a.tenant_id = t.tenant_id AND a.deleted_at IS NULL) AS article_pool_total, t.total_budget - t.spent_power AS remaining_budget`,
			dbtable.Postgres(models.SmartPublishTaskItem{}.TableName()), dbtable.Postgres(models.Article{}.TableName())), todayStart).
		Order("t.id DESC").Find(&rows).Error); err != nil {
		flog.Error("query mine smart_publish_task failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	for i := range rows {
		tp, _ := toUint64(rows[i]["today_published"])
		dc, _ := toUint64(rows[i]["daily_count"])
		todo := int64(dc) - int64(tp)
		if todo < 0 {
			todo = 0
		}
		rows[i]["today_todo"] = todo
	}
	if rows == nil {
		rows = []map[string]any{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}

// ClaimSmartPublishTask 认领智能发布任务(进行中->处理中,仅认领人可发稿)
func (l *SmartPublishTaskLogic) ClaimSmartPublishTask(id uint) (any, error) {
	now := time.Now()
	res := l.PG.Model(&models.SmartPublishTask{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND status = ?", id, bizstatus.SmartPublishTaskStatusActive).
		Updates(map[string]interface{}{
			"status":        bizstatus.SmartPublishTaskStatusClaimed,
			"claim_user_id": l.UserId,
			"claim_at":      now,
		})
	if res.Error != nil {
		flog.Error("claim smart_publish_task failed", zap.Error(res.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "认领失败")
	}
	if res.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在或已被认领")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "认领成功",
	}, nil
}

// ReleaseSmartPublishTask 释放智能发布任务(处理中->进行中,仅认领人可释放)
func (l *SmartPublishTaskLogic) ReleaseSmartPublishTask(id uint) (any, error) {
	res := l.PG.Model(&models.SmartPublishTask{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND status = ? AND claim_user_id = ?", id, bizstatus.SmartPublishTaskStatusClaimed, l.UserId).
		Updates(map[string]interface{}{
			"status":        bizstatus.SmartPublishTaskStatusActive,
			"claim_user_id": 0,
			"claim_at":      nil,
		})
	if res.Error != nil {
		flog.Error("release smart_publish_task failed", zap.Error(res.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "释放失败")
	}
	if res.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在或非本人认领")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "释放成功",
	}, nil
}

// SmartPublishTaskPool 查询任务工作台(任务信息+待发文章池+媒体池+发稿记录,仅认领人)
func (l *SmartPublishTaskLogic) SmartPublishTaskPool(id uint) (any, error) {
	var task models.SmartPublishTask
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ?", id).First(&task))
	if err != nil {
		flog.Error("query smart_publish_task for pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	if task.Status == bizstatus.SmartPublishTaskStatusActive || task.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "请先认领任务")
	}

	var articles []map[string]any
	artQ := l.PG.Model(&models.Article{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("user_id = ? AND article_class_id = ?", task.UserID, task.ArticleClassID)
	if task.Dedup {
		artQ = artQ.Where("id NOT IN (?)", l.PG.Model(&models.SmartPublishTaskItem{}).Where("task_id = ?", id).Select("article_id"))
	}
	if err := fit.HandleGormQueryError(artQ.Select("id, title, created_at").Order("id DESC").Find(&articles).Error); err != nil {
		flog.Error("query smart publish article pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayPublished int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SmartPublishTaskItem{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("task_id = ? AND publish_time >= ?", id, todayStart).Count(&todayPublished).Error); err != nil {
		flog.Error("count today published for pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	todayTodo := int64(task.DailyCount) - todayPublished
	if todayTodo < 0 {
		todayTodo = 0
	}

	var media []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table(fmt.Sprintf("%s AS f", dbtable.Postgres(models.MediaFavorite{}.TableName()))).
		Joins(fmt.Sprintf("JOIN %s AS m ON m.id = f.media_id AND m.tenant_id = f.tenant_id AND m.deleted_at IS NULL", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
		Where("f.tenant_id = ? AND f.group_id = ? AND m.status = 1 AND f.deleted_at IS NULL", l.TenantId, task.GroupID).
		Select("m.id, m.name, m.logo_url, m.site_url, m.power, m.publish_duration, m.publish_rate").
		Order("m.id DESC").Find(&media).Error); err != nil {
		flog.Error("query smart publish media pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var items []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table(fmt.Sprintf("%s AS i", dbtable.Postgres(models.SmartPublishTaskItem{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS a ON a.id = i.article_id AND a.tenant_id = i.tenant_id AND a.deleted_at IS NULL", dbtable.Postgres(models.Article{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS m ON m.id = i.media_id AND m.tenant_id = i.tenant_id AND m.deleted_at IS NULL", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
		Where("i.tenant_id = ? AND i.task_id = ? AND i.deleted_at IS NULL", l.TenantId, id).
		Select("i.id, i.article_id, i.media_id, i.publish_user_id, i.power, i.publish_url, i.publish_time, i.status, a.title AS article_title, m.name AS media_name").
		Order("i.id DESC").Find(&items).Error); err != nil {
		flog.Error("query smart publish task items for pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	fillPublishUser(l.Ctx, items)
	for i := range items {
		delete(items[i], "publish_user_id")
	}
	if items == nil {
		items = []map[string]any{}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"task":             task,
			"remaining_budget": task.TotalBudget - task.SpentPower,
			"today_published":  todayPublished,
			"today_todo":       todayTodo,
			"articles":         articles,
			"media":            media,
			"items":            items,
		},
	}, nil
}

// PublishSmartPublishTaskItem 智能发布任务发稿
func (l *SmartPublishTaskLogic) PublishSmartPublishTaskItem(id uint, req tenantmemberreq.PublishSmartPublishTaskItemRequest) (any, error) {
	var task models.SmartPublishTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ?", id).Select("id, user_id, group_id, article_class_id, start_time, end_time, daily_count, dedup, total_budget, spent_power, published_count, status, claim_user_id").First(&task))
	if err != nil {
		flog.Error("query smart_publish_task for publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taskTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}
	if task.Status != bizstatus.SmartPublishTaskStatusClaimed || task.ClaimUserID != l.UserId {
		return fres.ClientErrResp(fres.StatusClientErr, "请先认领任务")
	}

	now := time.Now()
	if now.Before(*task.StartTime) || now.After(*task.EndTime) {
		return fres.ClientErrResp(fres.StatusClientErr, "不在发稿周期内")
	}

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayCount int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SmartPublishTaskItem{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("task_id = ? AND publish_time >= ?", id, todayStart).Count(&todayCount).Error); err != nil {
		flog.Error("count today smart publish item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if int(todayCount) >= task.DailyCount {
		return fres.ClientErrResp(fres.StatusClientErr, "今日发布已达上限")
	}

	var article models.Article
	artTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ? AND article_class_id = ?", req.ArticleID, task.UserID, task.ArticleClassID).Select("id").First(&article))
	if err != nil {
		flog.Error("query article for smart publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if artTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章不在任务文章池")
	}
	if task.Dedup {
		var dupCount int64
		if err := fit.HandleGormQueryError(l.PG.Model(&models.SmartPublishTaskItem{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("task_id = ? AND article_id = ?", id, req.ArticleID).Count(&dupCount).Error); err != nil {
			flog.Error("check smart publish dedup failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if dupCount > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "该文章已发布")
		}
	}

	var media models.TenantSubmissionMedia
	mediaTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND status = 1", req.MediaID).Select("id, name, power").First(&media))
	if err != nil {
		flog.Error("query tenant_submission_media for smart publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if mediaTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在或已下架")
	}
	var inGroup int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.MediaFavorite{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("group_id = ? AND media_id = ?", task.GroupID, req.MediaID).Count(&inGroup).Error); err != nil {
		flog.Error("check media in group failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if inGroup == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不在任务媒体池")
	}

	remaining := task.TotalBudget - task.SpentPower
	if remaining < media.Power {
		return fres.ClientErrResp(fres.StatusClientErr, "剩余预算不足")
	}

	var accountClient userpb.UserAccountClient
	if media.Power > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
	}

	newRemaining := task.TotalBudget - task.SpentPower - media.Power
	completed := false
	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		item := models.SmartPublishTaskItem{
			TenantID:   l.TenantId,
			TaskID:     id,
			ArticleID:  req.ArticleID,
			MediaID:    req.MediaID,
			Dedup:      task.Dedup,
			Power:      media.Power,
			PublishURL: req.PublishURL,
			PublishAccount: func() string {
				if req.PublishAccount == "" {
					return "{}"
				}
				return req.PublishAccount
			}(),
			PublishUserID: l.UserId,
			PublishTime:   &now,
			Status:        bizstatus.SmartPublishTaskItemStatusPublished,
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}

		taskRes := tx.Model(&models.SmartPublishTask{}).Where("id = ? AND status = ?", id, bizstatus.SmartPublishTaskStatusClaimed).
			Updates(map[string]interface{}{
				"published_count": gorm.Expr("published_count + 1"),
				"spent_power":     gorm.Expr("spent_power + ?", media.Power),
			})
		if taskRes.Error != nil {
			return taskRes.Error
		}
		if taskRes.RowsAffected == 0 {
			return fmt.Errorf("任务状态已变更")
		}

		if err := tx.Model(&models.Article{}).Where("id = ?", req.ArticleID).
			Update("total_submission_count", gorm.Expr("total_submission_count + 1")).Error; err != nil {
			return err
		}

		if task.Dedup {
			newPublished := task.PublishedCount + 1
			var articleTotal int64
			if err := tx.Model(&models.Article{}).Where("tenant_id = ? AND user_id = ? AND article_class_id = ?", l.TenantId, task.UserID, task.ArticleClassID).Count(&articleTotal).Error; err != nil {
				return err
			}
			if newPublished >= uint(articleTotal) {
				completed = true
			}
		}
		if !completed {
			var powers []float64
			if err := tx.Model(&models.TenantSubmissionMedia{}).
				Joins(fmt.Sprintf("JOIN %s ON %s.media_id = %s.id AND %s.tenant_id = %s.tenant_id AND %s.deleted_at IS NULL",
					dbtable.Postgres(models.MediaFavorite{}.TableName()), dbtable.Postgres(models.MediaFavorite{}.TableName()), dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()),
					dbtable.Postgres(models.MediaFavorite{}.TableName()), dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()), dbtable.Postgres(models.MediaFavorite{}.TableName()))).
				Where(fmt.Sprintf("%s.tenant_id = ? AND %s.group_id = ? AND %s.status = 1",
					dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()), dbtable.Postgres(models.MediaFavorite{}.TableName()), dbtable.Postgres(models.TenantSubmissionMedia{}.TableName())), l.TenantId, task.GroupID).
				Pluck(fmt.Sprintf("%s.power", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName())), &powers).Error; err != nil {
				return err
			}
			if len(powers) > 0 {
				minPower := powers[0]
				for _, p := range powers[1:] {
					if p < minPower {
						minPower = p
					}
				}
				if newRemaining < minPower {
					completed = true
				}
			}
		}
		if completed {
			if err := tx.Model(&models.SmartPublishTask{}).Where("id = ?", id).Updates(map[string]interface{}{
				"status":      bizstatus.SmartPublishTaskStatusCompleted,
				"complete_at": now,
			}).Error; err != nil {
				return err
			}
		}

		if media.Power > 0 {
			deductResp, err := accountClient.DeductFrozen(accountscope.FeatureReservation(l.Ctx, strconv.FormatUint(uint64(id), 10)), &userpb.PreDeductRequest{
				UserId:  uint64(task.UserID),
				Amount:  media.Power,
				Subject: fmt.Sprintf("智能发布发稿-任务#%d 文章#%d", id, req.ArticleID),
				BizType: bizstatus.BizTypeSmartPublishTask,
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
		flog.Error("publish smart_publish_task_item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if completed && newRemaining > 0 {
		if accountClient == nil {
			conn, err := frpc.NewClient("user")
			if err == nil {
				defer conn.Close()
				accountClient = userpb.NewUserAccountClient(conn)
			}
		}
		if accountClient != nil {
			refundResp, err := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(task.UserID),
				Amount:  newRemaining,
				Subject: fmt.Sprintf("智能发布任务完成退回-任务#%d", id),
				BizType: bizstatus.BizTypeSmartPublishTask,
				BizId:   strconv.FormatUint(uint64(id), 10),
			})
			if err != nil || refundResp.Code != fres.StatusOK {
				flog.Error("[rpc] smart publish complete refund failed, need manual fix",
					zap.Uint("user_id", task.UserID),
					zap.Uint("task_id", id),
					zap.Float64("amount", newRemaining),
					zap.Error(err))
			}
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "发稿成功",
	}, nil
}

// SmartPublishTaskItemList 查询任务发稿明细列表
func (l *SmartPublishTaskLogic) SmartPublishTaskItemList(id uint, req tenantmemberreq.QuerySmartPublishTaskItemListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		return l.PG.Table(fmt.Sprintf("%s AS i", dbtable.Postgres(models.SmartPublishTaskItem{}.TableName()))).
			Joins(fmt.Sprintf("LEFT JOIN %s AS a ON a.id = i.article_id AND a.tenant_id = i.tenant_id AND a.deleted_at IS NULL", dbtable.Postgres(models.Article{}.TableName()))).
			Joins(fmt.Sprintf("LEFT JOIN %s AS m ON m.id = i.media_id AND m.tenant_id = i.tenant_id AND m.deleted_at IS NULL", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
			Where("i.tenant_id = ? AND i.task_id = ?", l.TenantId, id)
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count smart_publish_task_item failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(buildQuery().
		Select("i.id, i.article_id, i.media_id, i.power, i.publish_url, i.publish_user_id, i.publish_time, i.status, a.title AS article_title, m.name AS media_name").
		Order("i.id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query smart_publish_task_item list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	fillPublishUser(l.Ctx, rows)
	for i := range rows {
		delete(rows[i], "publish_user_id")
	}
	if rows == nil {
		rows = []map[string]any{}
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

func fillPublishUser(ctx context.Context, rows []map[string]any) {
	seen := make(map[uint64]struct{})
	var ids []uint64
	for _, row := range rows {
		if uid, ok := toUint64(row["publish_user_id"]); ok {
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

	resp, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(ctx, &userpb.BatchGetUserInfoRequest{
		Ids:    ids,
		Fields: "id,nick_name,avatar",
	})
	if err != nil {
		flog.Error("[rpc] batch get publish user info failed", zap.Error(err))
		return
	}

	var users []map[string]any
	if err := json.Unmarshal(resp.Result, &users); err != nil {
		flog.Error("unmarshal batch publish user info failed", zap.Error(err))
		return
	}

	userMap := make(map[uint64]map[string]any, len(users))
	for _, user := range users {
		if uid, ok := toUint64(user["id"]); ok {
			userMap[uid] = map[string]any{
				"nick_name": user["nick_name"],
				"avatar":    user["avatar"],
			}
		}
	}
	for i, row := range rows {
		if uid, ok := toUint64(row["publish_user_id"]); ok {
			if info, exists := userMap[uid]; exists {
				rows[i]["publish_user"] = info
			}
		}
	}
}

func (l *SmartPublishTaskLogic) sweepExpiredTasks(userId uint) {
	now := time.Now()
	q := l.PG.Model(&models.SmartPublishTask{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("status IN ? AND end_time < ?", []bizstatus.SmartPublishTaskStatus{
			bizstatus.SmartPublishTaskStatusActive, bizstatus.SmartPublishTaskStatusClaimed,
		}, now)
	if userId > 0 {
		q = q.Where("user_id = ?", userId)
	}
	var tasks []models.SmartPublishTask
	if err := q.Select("id, user_id, total_budget, spent_power").Find(&tasks).Error; err != nil {
		flog.Error("sweep query expired smart_publish_task failed", zap.Error(err))
		return
	}
	if len(tasks) == 0 {
		return
	}

	var accountClient userpb.UserAccountClient
	for _, t := range tasks {
		res := l.PG.Model(&models.SmartPublishTask{}).Where("id = ? AND status IN ?", t.ID, []bizstatus.SmartPublishTaskStatus{
			bizstatus.SmartPublishTaskStatusActive, bizstatus.SmartPublishTaskStatusClaimed,
		}).Updates(map[string]interface{}{
			"status":      bizstatus.SmartPublishTaskStatusCompleted,
			"complete_at": now,
		})
		if res.Error != nil {
			flog.Error("sweep complete smart_publish_task failed", zap.Uint("task_id", t.ID), zap.Error(res.Error))
			continue
		}
		if res.RowsAffected == 0 {
			continue
		}
		var fresh models.SmartPublishTask
		if err := fit.HandleGormQueryError(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ?", t.ID).Select("total_budget, spent_power").First(&fresh).Error); err != nil {
			flog.Error("re-fetch smart_publish_task for sweep refund failed", zap.Uint("task_id", t.ID), zap.Error(err))
			continue
		}
		remaining := fresh.TotalBudget - fresh.SpentPower
		if remaining > 0 {
			if accountClient == nil {
				conn, err := frpc.NewClient("user")
				if err != nil {
					flog.Error("[rpc] connect user service for sweep refund failed", zap.Uint("task_id", t.ID), zap.Error(err))
					continue
				}
				defer conn.Close()
				accountClient = userpb.NewUserAccountClient(conn)
			}
			refundResp, err := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(t.UserID),
				Amount:  remaining,
				Subject: fmt.Sprintf("智能发布任务过期自动完成-任务#%d", t.ID),
				BizType: bizstatus.BizTypeSmartPublishTask,
				BizId:   strconv.FormatUint(uint64(t.ID), 10),
			})
			if err != nil || refundResp.Code != fres.StatusOK {
				flog.Error("[rpc] sweep refund failed, need manual fix",
					zap.Uint("task_id", t.ID), zap.Uint("user_id", t.UserID),
					zap.Float64("amount", remaining), zap.Error(err))
			}
		}
	}
}
