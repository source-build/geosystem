package aidiagnose

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	aidiagnosereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/aidiagnose"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	geoRediskeys "sourcebuild.cn/code/microservices/geo/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	rabbitmqtypes "sourcebuild.cn/code/microservices/geo/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/mq/queues"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

type AIDiagnoseTaskLogic struct {
	PG       *gorm.DB            // 普通诊断任务与报告数据库。
	Ctx      context.Context     // 请求上下文，用于调用用户服务。
	Svc      *svc.ServiceContext // Redis 等其他服务依赖。
	TenantId string              // 当前租户 ID。
	UserId   uint                // 当前用户 ID。
}

type diagnosisReportReferenceMaterial struct {
	Platform      string `json:"platform"`
	Question      string `json:"question"`
	Angle         string `json:"angle"`
	UserScenario  string `json:"user_scenario"`
	HasSearch     bool   `json:"has_search"`
	SearchResults any    `json:"search_results"`
}

func hasDiagnosisReferenceMaterial(searchResults any) bool {
	switch value := searchResults.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(value) != ""
	case []any:
		return len(value) > 0
	case map[string]any:
		return len(value) > 0
	default:
		return true
	}
}

func extractDiagnosisReportReferenceMaterials(taskId uint, rawResponses map[string]string) []diagnosisReportReferenceMaterial {
	materials := make([]diagnosisReportReferenceMaterial, 0)
	platforms := make([]string, 0, len(rawResponses))
	for platform := range rawResponses {
		platforms = append(platforms, platform)
	}
	sort.Strings(platforms)

	for _, platform := range platforms {
		var contents []rabbitmqtypes.AIDiagnosisAcceptDataContent
		if err := json.Unmarshal([]byte(rawResponses[platform]), &contents); err != nil {
			flog.Error("解析诊断报告引用资料失败", zap.Uint("taskId", taskId), zap.String("platform", platform), zap.Error(err))
			continue
		}
		for _, content := range contents {
			if !content.Output.HasSearch || !hasDiagnosisReferenceMaterial(content.Output.SearchResults) {
				continue
			}
			materials = append(materials, diagnosisReportReferenceMaterial{
				Platform:      platform,
				Question:      content.Input.Question,
				Angle:         content.Input.Angle,
				UserScenario:  content.Input.UserScenario,
				HasSearch:     content.Output.HasSearch,
				SearchResults: content.Output.SearchResults,
			})
		}
	}

	return materials
}

// CreateAIDiagnoseTask 创建AI诊断任务
func (l *AIDiagnoseTaskLogic) CreateAIDiagnoseTask(platformId string, req aidiagnosereq.CreateAIDiagnoseTaskRequest) (any, error) {
	tenantId := l.TenantId
	userId := l.UserId
	req.CityName = strings.TrimSpace(req.CityName)
	if req.CityCode < 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "城市行政代码必须为正整数")
	}
	hasCityCode := req.CityCode > 0
	hasCityName := req.CityName != ""
	if hasCityCode != hasCityName {
		return fres.ClientErrResp(fres.StatusClientErr, "城市名称和行政代码必须同时传入")
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	pricingClient := userpb.NewTenantPricingClient(conn)

	taskPriceResp, err := pricingClient.GetTenantPricing(l.Ctx, &userpb.GetTenantPricingRequest{
		TenantId: tenantId,
		Key:      "ai_diagnose_task_price",
	})
	if err != nil {
		flog.Error("[rpc] get tenant task pricing failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if !taskPriceResp.Exists {
		return fres.ClientErrResp(fres.StatusClientErr, "所属租户的诊断任务定价未配置，请联系管理员配置")
	}

	consumptionAmount := taskPriceResp.Value

	payer := diagnosistask.Payer{TenantId: tenantId, UserId: userId, PlatformId: platformId}
	sufficient, err := payer.CheckBalance(l.Ctx, conn, consumptionAmount)
	if err != nil {
		flog.Error("[rpc] check balance failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if !sufficient {
		return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
	}

	settingResp, err := userpb.NewUserSettingClient(conn).GetUserSetting(l.Ctx, &userpb.GetUserSettingRequest{
		UserId: uint64(userId),
		Key:    "ai_diagnose_max_concurrent",
	})
	if err != nil {
		flog.Error("[rpc] get user setting failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	maxConcurrent := uint8(5)
	if settingResp.Exists {
		if v, parseErr := strconv.ParseUint(settingResp.Value, 10, 8); parseErr == nil {
			maxConcurrent = uint8(v)
		}
	}

	var activeCount int64
	if err := l.PG.Model(&models.AIDiagnoseTask{}).Where("user_id = ? AND status IN ?", userId, []bizstatus.AIDiagnoseTaskStatus{
		bizstatus.AIDiagnoseTaskSubmitted,
		bizstatus.AIDiagnoseTaskServerQueueing,
		bizstatus.AIDiagnoseTaskClientQueueing,
		bizstatus.AIDiagnoseTaskProcessing,
		bizstatus.AIDiagnoseGenerateReportProcessing,
	}).Count(&activeCount).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询进行中的诊断任务失败", err)
	}
	if env.IsProduction() {
		if activeCount >= int64(maxConcurrent) {
			return fres.ClientErrResp(fres.StatusClientErr, "进行中的诊断任务数量已达上限")
		}
	}

	var task models.AIDiagnoseTask
	preDeducted := false

	amount := consumptionAmount

	err = l.PG.Transaction(func(tx *gorm.DB) error {
		task = models.AIDiagnoseTask{
			TenantID:              tenantId,
			UserID:                userId,
			UserPlatformID:        platformId,
			Name:                  req.Name,
			IndustryKeywords:      strings.Join(req.IndustryKeywords, ","),
			AiPlatforms:           strings.Join(req.AiPlatforms, ","),
			CityCode:              req.CityCode,
			CityName:              req.CityName,
			DiagnoseResultOptions: 1,
			TaskPrice:             taskPriceResp.Value,
			SuggestReportPrice:    0,
			ConsumptionAmount:     amount,
			SubmitTime:            new(time.Now()),
			Status:                bizstatus.AIDiagnoseTaskSubmitted,
		}
		if err = tx.Create(&task).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = payer.PreDeduct(l.Ctx, conn, amount, fmt.Sprintf("AI诊断任务-%s", req.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		preDeducted = true
		return nil
	})
	if err != nil {
		flog.Error("[db] create ai diagnose task failed", zap.Error(err))
		if preDeducted {
			if compErr := payer.ReturnPreDeduct(l.Ctx, conn, amount, fmt.Sprintf("AI诊断任务失败退回-%s", req.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); compErr != nil {
				flog.Error("[rpc] compensate return pre deduct failed, need manual fix",
					zap.Uint("user_id", userId),
					zap.Float64("amount", amount),
					zap.Error(compErr))
			}
		}
		if task.ID > 0 {
			l.Svc.Redis.Del(l.Ctx, geoRediskeys.AIDiagnosisPromptsKey(task.ID))
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建诊断任务失败")
	}

	go func() {
		aiErr := func() error {
			pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
			promptResp, err := l.Svc.Redis.HGet(context.Background(), pkey, "ai_diagnosis_brand_prompt").Result()
			if err != nil && !errors.Is(err, redis.Nil) {
				flog.Error("[redis] get ai diagnosis brand prompt failed", zap.Error(err))
				return err
			}
			if promptResp == "" {
				return fmt.Errorf("提示词模板未配置")
			}

			template := prompt.FromMessages(schema.FString, schema.SystemMessage(promptResp), schema.UserMessage("请开始生成"))
			variables := map[string]any{
				"brand_name":        req.Name,
				"industry_keywords": strings.Join(req.IndustryKeywords, ","),
				"city_code":         req.CityCode,
				"city_name":         req.CityName,
				"city":              diagnosistask.CityPromptRule(req.CityCode, req.CityName),
			}
			messages, err := template.Format(context.Background(), variables)
			if err != nil {
				return err
			}

			ml, err := model.GetMasterModel()
			if err != nil {
				return err
			}
			msgResp, err := ml.Generate(context.Background(), messages)
			if msgResp != nil && msgResp.ResponseMeta != nil && msgResp.ResponseMeta.Usage != nil && msgResp.ResponseMeta.Usage.TotalTokens > 0 {
				if tokenErr := l.PG.WithContext(context.Background()).Model(&models.AIDiagnoseTask{}).Where("id = ?", task.ID).Updates(map[string]interface{}{
					"question_token_count": gorm.Expr("question_token_count + ?", msgResp.ResponseMeta.Usage.TotalTokens),
					"total_token_count":    gorm.Expr("total_token_count + ?", msgResp.ResponseMeta.Usage.TotalTokens),
				}).Error; tokenErr != nil {
					flog.Error("increment ai diagnosis question token count failed", zap.Uint("taskId", task.ID), zap.Error(tokenErr))
				}
			}
			if err != nil {
				return err
			}

			raw := strings.TrimPrefix(strings.TrimSuffix(msgResp.Content, " ```"), "```json\n")

			promptKey := geoRediskeys.AIDiagnosisPromptsKey(task.ID)
			if cacheErr := l.Svc.Redis.HSet(context.Background(), promptKey, "question", raw).Err(); cacheErr != nil {
				return cacheErr
			}
			l.Svc.Redis.Expire(context.Background(), promptKey, time.Hour)

			return nil
		}()
		if aiErr != nil {
			flog.Error("[ai] generate prompts failed, cancelling task", zap.Uint("taskId", task.ID), zap.Error(aiErr))
			l.cancelTask(task.ID, payer, amount, req.Name, "AI提示词生成失败")
			return
		}

		mq, mqErr := queues.NewAIDiagnosisQueue()
		if mqErr != nil {
			flog.Error("[mq] new ai diagnosis queue failed", zap.Uint("taskId", task.ID), zap.Error(mqErr))
			l.Svc.Redis.Del(context.Background(), geoRediskeys.AIDiagnosisPromptsKey(task.ID))
			l.cancelTask(task.ID, payer, amount, req.Name, "消息队列连接失败")
			return
		}
		defer mq.Close()

		if pubErr := mq.Publish(fit.H{"task_id": task.ID}); pubErr != nil {
			flog.Error("[mq] publish ai diagnosis task failed", zap.Uint("taskId", task.ID), zap.Error(pubErr))
			l.Svc.Redis.Del(context.Background(), geoRediskeys.AIDiagnosisPromptsKey(task.ID))
			l.cancelTask(task.ID, payer, amount, req.Name, "消息队列写入失败")
			return
		}

		l.PG.WithContext(context.Background()).Model(&models.AIDiagnoseTask{}).Where("id = ? AND status = ?", task.ID, bizstatus.AIDiagnoseTaskSubmitted).Updates(map[string]any{
			"status":                  bizstatus.AIDiagnoseTaskServerQueueing,
			"server_queue_start_time": time.Now(),
		})

		flog.Info("[ai] task prompts generated and queued", zap.Uint("taskId", task.ID))
	}()

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "创建成功",
		Result: fit.H{
			"id": task.ID,
		},
	}, nil
}

func (l *AIDiagnoseTaskLogic) cancelTask(taskID uint, payer diagnosistask.Payer, amount float64, taskName, reason string) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[compensate] connect user service failed, need manual fix",
			zap.Uint("taskId", taskID),
			zap.Uint("userId", payer.UserId),
			zap.Float64("amount", amount),
			zap.Error(err))
		return
	}
	defer conn.Close()

	if dbErr := l.PG.WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status = ?", taskID, bizstatus.AIDiagnoseTaskSubmitted).
			Updates(map[string]any{
				"status":           bizstatus.AIDiagnoseTaskFailed,
				"exception_stage":  1,
				"exception_reason": reason,
				"finish_time":      time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		if compErr := payer.ReturnPreDeduct(context.Background(), conn, amount, fmt.Sprintf("AI诊断任务失败退回-%s", taskName), "ai_diagnose_task", strconv.Itoa(int(taskID))); compErr != nil {
			return compErr
		}

		return nil
	}); dbErr != nil {
		flog.Error("[compensate] cancel task failed, need manual fix",
			zap.Uint("taskId", taskID),
			zap.Uint("userId", payer.UserId),
			zap.Float64("amount", amount),
			zap.Error(dbErr))
	}
}

// LatestTaskList 查询最新未完成任务列表
func (l *AIDiagnoseTaskLogic) LatestTaskList() (any, error) {
	userId := l.UserId
	var tasks []map[string]any
	err := l.PG.Model(&models.AIDiagnoseTask{}).Select("id, name, industry_keywords, ai_platforms, city_code, city_name, status, submit_time, finish_time,consumption_amount").
		Where("user_id = ? AND status IN ?", userId, []bizstatus.AIDiagnoseTaskStatus{
			bizstatus.AIDiagnoseTaskSubmitted,
			bizstatus.AIDiagnoseTaskServerQueueing,
			bizstatus.AIDiagnoseTaskClientQueueing,
			bizstatus.AIDiagnoseTaskProcessing,
			bizstatus.AIDiagnoseGenerateReportProcessing,
			bizstatus.AIDiagnoseTaskCompleted,
		}).
		Order("created_at DESC NULLS LAST, id DESC").
		Find(&tasks).Error
	if err != nil {
		flog.Error("查询最新任务列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: tasks,
	}, nil
}

// CancelAIDiagnoseTask 取消AI诊断任务（仅已提交、服务端排队中可取消）
func (l *AIDiagnoseTaskLogic) CancelAIDiagnoseTask(req aidiagnosereq.CancelAIDiagnoseTaskRequest) (any, error) {
	userId := l.UserId
	var task models.AIDiagnoseTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(
		l.PG.Select("id, user_id, tenant_id, user_platform_id, name, consumption_amount, status").Take(&task, "id = ? AND user_id = ?", req.TaskId, userId),
	)
	if err != nil {
		flog.Error("查询任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taskTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	if task.Status != bizstatus.AIDiagnoseTaskSubmitted && task.Status != bizstatus.AIDiagnoseTaskServerQueueing {
		return fres.ClientErrResp(fres.StatusClientErr, "当前任务状态不可取消")
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
	amount := task.ConsumptionAmount

	errTaskStatusChanged := errors.New("当前任务状态不可取消")
	err = l.PG.Transaction(func(dbTx *gorm.DB) error {
		result := dbTx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status IN ?", task.ID, []bizstatus.AIDiagnoseTaskStatus{
			bizstatus.AIDiagnoseTaskSubmitted,
			bizstatus.AIDiagnoseTaskServerQueueing,
		}).Update("status", bizstatus.AIDiagnoseTaskCancelled)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errTaskStatusChanged
		}

		if err := payer.ReturnPreDeduct(l.Ctx, conn, amount, fmt.Sprintf("取消AI诊断任务-%s", task.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); err != nil {
			return err
		}

		return nil
	})
	if errors.Is(err, errTaskStatusChanged) {
		return fres.ClientErrResp(fres.StatusClientErr, "当前任务状态不可取消")
	}
	if err != nil {
		flog.Error("取消任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "取消成功",
	}, nil
}

// AdminCancelAIDiagnoseTask 管理员取消非终态诊断任务，按需退回预扣款
func (l *AIDiagnoseTaskLogic) AdminCancelAIDiagnoseTask(req aidiagnosereq.AdminCancelAIDiagnoseTaskRequest) (any, error) {
	var task models.AIDiagnoseTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(
		l.PG.Select("id, user_id, tenant_id, user_platform_id, name, consumption_amount, status").Take(&task, "id = ?", req.TaskId),
	)
	if err != nil {
		flog.Error("查询任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taskTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}
	if task.Status == bizstatus.AIDiagnoseTaskCancelled || task.Status == bizstatus.AIDiagnoseTaskFailed || task.Status == bizstatus.AIDiagnoseTaskCompleted {
		return fres.ClientErrResp(fres.StatusClientErr, "任务已结束，不可取消")
	}

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员取消"
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
	amount := task.ConsumptionAmount

	errTaskStatusChanged := errors.New("任务状态已变化")
	err = l.PG.Transaction(func(dbTx *gorm.DB) error {
		result := dbTx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status IN ?", task.ID, []bizstatus.AIDiagnoseTaskStatus{
			bizstatus.AIDiagnoseTaskSubmitted,
			bizstatus.AIDiagnoseTaskServerQueueing,
			bizstatus.AIDiagnoseTaskClientQueueing,
			bizstatus.AIDiagnoseTaskProcessing,
			bizstatus.AIDiagnoseGenerateReportProcessing,
		}).Updates(map[string]any{
			"status":           bizstatus.AIDiagnoseTaskCancelled,
			"exception_reason": reason,
			"finish_time":      time.Now(),
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errTaskStatusChanged
		}

		// 同一事务内取消任务和报告，任何数据库写入失败都不继续退款。
		if err := markDiagnosisReportCancelled(dbTx, task.ID, time.Now()); err != nil {
			return err
		}

		if req.Refund {
			if err := payer.ReturnPreDeduct(l.Ctx, conn, amount, fmt.Sprintf("管理员取消AI诊断任务-%s", task.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); err != nil {
				return err
			}
		}

		return nil
	})
	if errors.Is(err, errTaskStatusChanged) {
		return fres.ClientErrResp(fres.StatusClientErr, "任务状态已变化，请刷新后重试")
	}
	if err != nil {
		flog.Error("管理员取消任务失败", zap.Uint("taskId", task.ID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消失败")
	}

	l.Svc.Redis.Del(context.Background(), geoRediskeys.AIDiagnosisPromptsKey(task.ID))

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "取消成功",
	}, nil
}

// GetDiagnosisReportList 获取诊断报告列表
func (l *AIDiagnoseTaskLogic) GetDiagnosisReportList(req aidiagnosereq.GetDiagnosisReportListRequest, tenantScope bool) (any, error) {
	var tasks []map[string]any
	db := l.PG.Model(&models.AIDiagnoseTask{}).
		Select("id, user_id, name, ai_platforms, city_code, city_name, status, current_progress, submit_time, task_start_time, finish_time, exception_reason").
		Where("tenant_id = ?", l.TenantId)
	if !tenantScope || req.OwnOnly {
		db = db.Where("user_id = ?", l.UserId)
	}

	if req.Name != "" {
		db = db.Where("name ILIKE ?", "%"+req.Name+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	db = db.Order("created_at DESC NULLS LAST, id DESC")

	var total int64
	err := fit.HandleGormQueryError(db.Offset(req.Offset()).Limit(req.PageSize).Find(&tasks).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		flog.Error("查询诊断报告列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	if len(tasks) == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: map[string]interface{}{
				"rows":  []any{},
				"total": 0,
			},
		}, nil
	}

	taskIDs := make([]uint, 0, len(tasks))
	ownTaskIDs := make([]uint, 0, len(tasks))
	for _, t := range tasks {
		if id, ok := diagnosisTaskID(t["id"]); ok {
			taskIDs = append(taskIDs, id)
			if userId, ok := diagnosisTaskID(t["user_id"]); ok && userId == l.UserId {
				ownTaskIDs = append(ownTaskIDs, id)
			}
		}
	}

	// 报告只按已经分页且通过权限检查的任务 ID 批量查询。
	var reports []models.DiagnosisReportRow
	if len(taskIDs) > 0 {
		err := l.PG.Model(&models.DiagnosisReportRow{}).
			Select("DISTINCT ON (task_id) task_id, "+diagnosisReportListDocument).
			Where("task_id IN ?", taskIDs).
			Order("task_id, created_at DESC, report_id DESC").Find(&reports).Error
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil, err
			}
			flog.Error("查询诊断报告失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "查询报告数据失败")
		}
	}
	reportMap := make(map[uint]json.RawMessage, len(reports))
	for _, row := range reports {
		reportMap[row.TaskID] = row.Document
	}

	optimizeMap := make(map[uint]fit.H, len(ownTaskIDs))
	if len(ownTaskIDs) > 0 {
		var optimizeReports []models.AIDiagnoseOptimizeReport
		if err := fit.HandleGormQueryError(l.PG.Model(&models.AIDiagnoseOptimizeReport{}).
			Select("id, diagnose_task_id, status").
			Where("tenant_id = ? AND user_id = ? AND diagnose_task_id IN ?", l.TenantId, l.UserId, ownTaskIDs).
			Find(&optimizeReports).Error); err != nil {
			if errors.Is(err, context.Canceled) {
				return nil, err
			}
			flog.Error("查询诊断任务的优化报告失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		}
		for _, report := range optimizeReports {
			if existing, ok := optimizeMap[report.DiagnoseTaskID]; ok && existing["id"].(uint) >= report.ID {
				continue
			}
			optimizeMap[report.DiagnoseTaskID] = fit.H{"id": report.ID, "status": report.Status}
		}
	}

	for _, t := range tasks {
		if id, ok := diagnosisTaskID(t["id"]); ok {
			t["report"] = reportMap[id]
			if brief := optimizeMap[id]; brief != nil {
				t["has_optimize_report"] = true
				t["latest_optimize_report"] = brief
			} else {
				t["has_optimize_report"] = false
			}
		}
	}
	if tenantScope {
		l.fillDiagnosisReportInitiators(tasks)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows":  tasks,
			"total": total,
		},
	}, nil
}

// diagnosisTaskID 兼容 GORM 模型扫描的无符号 ID 与 PostgreSQL bigint 的有符号值。
func diagnosisTaskID(value any) (uint, bool) {
	switch id := value.(type) {
	case uint:
		return id, id != 0
	case int64:
		return uint(id), id > 0 && uint64(id) <= uint64(^uint(0))
	default:
		return 0, false
	}
}

func (l *AIDiagnoseTaskLogic) fillDiagnosisReportInitiators(tasks []map[string]any) {
	seen := make(map[uint]struct{})
	ids := make([]uint64, 0, len(tasks))
	for _, task := range tasks {
		if id, ok := diagnosisTaskID(task["user_id"]); ok {
			if _, exists := seen[id]; !exists {
				seen[id] = struct{}{}
				ids = append(ids, uint64(id))
			}
		}
	}
	if len(ids) == 0 {
		return
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("连接用户服务失败", zap.Error(err))
		return
	}
	defer conn.Close()

	resp, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(l.Ctx, &userpb.BatchGetUserInfoRequest{
		Ids:    ids,
		Fields: "id,nick_name,avatar,platform_id",
	})
	if err != nil {
		flog.Error("批量查询诊断报告发起人失败", zap.Error(err))
		return
	}

	var users []map[string]any
	if err := json.Unmarshal(resp.Result, &users); err != nil {
		flog.Error("解析诊断报告发起人失败", zap.Error(err))
		return
	}
	userMap := make(map[uint]map[string]any, len(users))
	for _, user := range users {
		if id, ok := user["id"].(float64); ok {
			userMap[uint(id)] = user
		}
	}
	for _, task := range tasks {
		if id, ok := diagnosisTaskID(task["user_id"]); ok {
			if user, exists := userMap[id]; exists {
				task["initiator"] = user
			}
		}
	}
}

// GetDiagnosisReportDetail 获取诊断报告详情
func (l *AIDiagnoseTaskLogic) GetDiagnosisReportDetail(taskId uint, tenantScope bool) (any, error) {
	var task map[string]any
	query := l.PG.Model(&models.AIDiagnoseTask{}).Where("id = ? AND tenant_id = ?", taskId, l.TenantId)
	if !tenantScope {
		query = query.Where("user_id = ?", l.UserId)
	}
	taskTx, err := fit.HandleGormQueryErrorFromTx(query.Take(&task))
	if err != nil {
		flog.Error("查询诊断任务失败", zap.Uint("taskId", taskId), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if taskTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	row, found, err := findDiagnosisReport(l.PG, taskId)
	if err != nil {
		flog.Error("查询诊断报告失败", zap.Uint("taskId", taskId), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询报告数据失败")
	}

	var report json.RawMessage
	referenceMaterials := make([]diagnosisReportReferenceMaterial, 0)
	if found {
		report = row.Document

		var document models.DiagnosisReportDocument
		if err := json.Unmarshal(row.Document, &document); err != nil {
			flog.Error("解析诊断报告引用资料失败", zap.Uint("taskId", taskId), zap.Error(err))
		} else {
			referenceMaterials = extractDiagnosisReportReferenceMaterials(taskId, document.AiRawResponses)
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"task":                task,
			"report":              report,
			"reference_materials": referenceMaterials,
		},
	}, nil
}
