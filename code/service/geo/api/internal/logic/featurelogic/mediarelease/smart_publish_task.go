package mediarelease

import (
	"context"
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
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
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

// CreateSmartPublishTask 新建智能发布任务
func (l *SmartPublishTaskLogic) CreateSmartPublishTask(req modulereq.CreateSmartPublishTaskRequest) (any, error) {
	var existing models.SmartPublishTask
	extTx, _ := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("user_id = ? AND idempotency_key = ?", l.UserId, req.IdempotencyKey).Select("id").First(&existing))
	if extTx.RowsAffected > 0 {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": existing.ID}}, nil
	}

	start, err := time.ParseInLocation("2006-01-02", req.StartTime, time.Local)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "开始时间格式错误")
	}
	end, err := time.ParseInLocation("2006-01-02", req.EndTime, time.Local)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "结束时间格式错误")
	}
	end = end.Add(24*time.Hour - time.Second)
	if !start.Before(end) {
		return fres.ClientErrResp(fres.StatusClientErr, "开始时间需早于结束时间")
	}

	var group models.MediaFavoriteGroup
	groupTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", req.GroupID, l.UserId).Select("id").First(&group))
	if err != nil {
		flog.Error("query media_favorite_group for smart publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if groupTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体分组不存在")
	}
	var mediaCount int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.MediaFavorite{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("group_id = ?", req.GroupID).Count(&mediaCount).Error); err != nil {
		flog.Error("count media_favorite failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if mediaCount == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体分组下无媒体")
	}

	var ac models.ArticleClass
	acTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", req.ArticleClassID, l.UserId).Select("id").First(&ac))
	if err != nil {
		flog.Error("query article_class for smart publish failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if acTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章分类不存在")
	}
	var articleCount int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.Article{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("article_class_id = ? AND user_id = ?", req.ArticleClassID, l.UserId).Count(&articleCount).Error); err != nil {
		flog.Error("count article failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if articleCount == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章分类下无文章")
	}

	var accountClient userpb.UserAccountClient
	if req.TotalBudget > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
		checkResp, err := accountClient.CheckBalance(accountscope.FeatureBalance(l.Ctx), &userpb.CheckBalanceRequest{
			UserId: uint64(l.UserId),
			Amount: req.TotalBudget,
		})
		if err != nil {
			flog.Error("[rpc] check smart publish balance failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if !checkResp.Sufficient {
			return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
		}
	}

	var taskID uint
	preDeducted := false
	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		task := models.SmartPublishTask{
			TenantID:       l.TenantId,
			UserID:         l.UserId,
			Name:           req.Name,
			IdempotencyKey: req.IdempotencyKey,
			GroupID:        req.GroupID,
			ArticleClassID: req.ArticleClassID,
			StartTime:      &start,
			EndTime:        &end,
			DailyCount:     req.DailyCount,
			Dedup:          req.Dedup,
			TotalBudget:    req.TotalBudget,
			Status:         bizstatus.SmartPublishTaskStatusActive,
			Remark:         req.Remark,
		}
		if err := tx.Create(&task).Error; err != nil {
			return err
		}
		taskID = task.ID

		if req.TotalBudget > 0 {
			deductResp, err := accountClient.PreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  req.TotalBudget,
				Subject: fmt.Sprintf("智能发布任务-%s", req.Name),
				BizType: bizstatus.BizTypeSmartPublishTask,
				BizId:   strconv.FormatUint(uint64(task.ID), 10),
			})
			if err != nil {
				flog.Error("[rpc] pre deduct smart publish failed", zap.Error(err))
				return err
			}
			if deductResp.Code != fres.StatusOK {
				return fmt.Errorf("预扣款失败 code=%d", deductResp.Code)
			}
			preDeducted = true
		}
		return nil
	}); err != nil {
		var race models.SmartPublishTask
		raceTx, _ := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
			Where("user_id = ? AND idempotency_key = ?", l.UserId, req.IdempotencyKey).Select("id").First(&race))
		if raceTx.RowsAffected > 0 {
			return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": race.ID}}, nil
		}
		flog.Error("create smart_publish_task failed", zap.Error(err))
		if preDeducted {
			if _, compErr := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  req.TotalBudget,
				Subject: fmt.Sprintf("智能发布任务失败退回-%s", req.Name),
				BizType: bizstatus.BizTypeSmartPublishTask,
				BizId:   strconv.FormatUint(uint64(taskID), 10),
			}); compErr != nil {
				flog.Error("[rpc] compensate return smart publish failed, need manual fix",
					zap.Uint("user_id", l.UserId),
					zap.Uint("task_id", taskID),
					zap.Float64("amount", req.TotalBudget),
					zap.Error(compErr))
			}
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "创建成功",
		Result: fit.H{
			"id": taskID,
		},
	}, nil
}

// SmartPublishTaskList 查询我的智能发布任务列表
func (l *SmartPublishTaskLogic) SmartPublishTaskList(req modulereq.QuerySmartPublishTaskListRequest) (any, error) {
	l.sweepExpiredTasks(l.UserId)

	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.SmartPublishTask{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId)
		if req.Status != nil {
			q = q.Where("status = ?", *req.Status)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count smart_publish_task failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.SmartPublishTask
	if err := fit.HandleGormQueryError(buildQuery().Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query smart_publish_task list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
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

// SmartPublishTaskDetail 查询智能发布任务详情(含池规模、进度与发稿记录)
func (l *SmartPublishTaskLogic) SmartPublishTaskDetail(id uint) (any, error) {
	var task models.SmartPublishTask
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", id, l.UserId).First(&task))
	if err != nil {
		flog.Error("query smart_publish_task failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	var articleTotal, mediaTotal int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.Article{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("article_class_id = ? AND user_id = ?", task.ArticleClassID, task.UserID).Count(&articleTotal).Error); err != nil {
		flog.Error("count article pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.MediaFavorite{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("group_id = ?", task.GroupID).Count(&mediaTotal).Error); err != nil {
		flog.Error("count media pool failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var items []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table(fmt.Sprintf("%s AS i", dbtable.Postgres(models.SmartPublishTaskItem{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS a ON a.id = i.article_id AND a.tenant_id = i.tenant_id AND a.deleted_at IS NULL", dbtable.Postgres(models.Article{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS m ON m.id = i.media_id AND m.tenant_id = i.tenant_id AND m.deleted_at IS NULL", dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
		Where("i.tenant_id = ? AND i.task_id = ? AND i.deleted_at IS NULL", l.TenantId, id).
		Select("i.id, i.article_id, i.media_id, i.power, i.publish_url, i.publish_time, i.status, a.title AS article_title, m.name AS media_name").
		Order("i.id DESC").Find(&items).Error); err != nil {
		flog.Error("query smart publish task items for detail failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if items == nil {
		items = []map[string]any{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: fit.H{"task": task, "article_pool_total": articleTotal, "media_pool_total": mediaTotal, "remaining_budget": task.TotalBudget - task.SpentPower, "items": items},
	}, nil
}

// CancelSmartPublishTask 终止智能发布任务(退余量)
func (l *SmartPublishTaskLogic) CancelSmartPublishTask(id uint, req modulereq.CancelSmartPublishTaskRequest) (any, error) {
	var task models.SmartPublishTask
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", id, l.UserId).Select("id, total_budget, spent_power, status").First(&task))
	if err != nil {
		flog.Error("query smart_publish_task for cancel failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}
	if task.Status != bizstatus.SmartPublishTaskStatusActive && task.Status != bizstatus.SmartPublishTaskStatusClaimed {
		return fres.ClientErrResp(fres.StatusClientErr, "仅进行中或处理中的任务可终止")
	}

	now := time.Now()
	res := l.PG.Model(&models.SmartPublishTask{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ? AND status IN ?", id, l.UserId, []bizstatus.SmartPublishTaskStatus{
			bizstatus.SmartPublishTaskStatusActive, bizstatus.SmartPublishTaskStatusClaimed,
		}).
		Updates(map[string]interface{}{
			"status":        bizstatus.SmartPublishTaskStatusTerminated,
			"cancel_at":     now,
			"cancel_reason": req.CancelReason,
		})
	if res.Error != nil {
		flog.Error("cancel smart_publish_task failed", zap.Error(res.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "终止失败")
	}
	if res.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务状态已变更")
	}

	var fresh models.SmartPublishTask
	if err := fit.HandleGormQueryError(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", id, l.UserId).Select("total_budget, spent_power").First(&fresh).Error); err != nil {
		flog.Error("re-fetch smart_publish_task for refund failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	remaining := fresh.TotalBudget - fresh.SpentPower
	if remaining > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service for refund failed, need manual fix", zap.Uint("task_id", id), zap.Float64("amount", remaining), zap.Error(err))
			return fres.ResponseOK{Code: fres.StatusOK, Msg: "终止成功"}, nil
		}
		defer conn.Close()
		refundResp, err := userpb.NewUserAccountClient(conn).ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
			UserId:  uint64(l.UserId),
			Amount:  remaining,
			Subject: fmt.Sprintf("智能发布任务终止退回-任务#%d", id),
			BizType: bizstatus.BizTypeSmartPublishTask,
			BizId:   strconv.FormatUint(uint64(id), 10),
		})
		if err != nil || refundResp.Code != fres.StatusOK {
			flog.Error("[rpc] cancel refund failed, need manual fix",
				zap.Uint("task_id", id), zap.Float64("amount", remaining), zap.Error(err))
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "终止成功",
	}, nil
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
