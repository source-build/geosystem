package logic

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"sort"

	"github.com/avast/retry-go/v4"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	geoRediskeys "sourcebuild.cn/code/microservices/geo/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

type AIDiagnosisLogic struct {
	msg  amqp091.Delivery
	data map[string]interface{}
}

func NewAIDiagnosisLogic(msg amqp091.Delivery, data []byte) (*AIDiagnosisLogic, error) {
	var v map[string]interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		flog.Error("[mq] ai diagnosis logic unmarshal failed", zap.Error(err))
		return nil, err
	}

	return &AIDiagnosisLogic{
		msg:  msg,
		data: v,
	}, nil
}

func (a *AIDiagnosisLogic) ack() {
	if err := a.msg.Ack(false); err != nil {
		flog.Error("[mq] ai diagnosis task queue ack failed", zap.Error(err))
	}
}

func (a *AIDiagnosisLogic) nack() {

	if err := a.msg.Nack(false, true); err != nil {
		flog.Error("mq nack failed", zap.Error(err))
	}
}

func (a *AIDiagnosisLogic) getTaskID() int64 {
	taskID, ok := a.data["task_id"].(float64)
	if !ok {
		return 0
	}
	return int64(taskID)
}

func (a *AIDiagnosisLogic) Handle() {
	taskID := a.getTaskID()
	if taskID == 0 {
		a.ack()
		return
	}

	var task models.AIDiagnoseTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(fit.PG.Select("id,ai_platforms,is_timeout_wait,name,industry_keywords,city_code,city_name,status,created_at").Model(&models.AIDiagnoseTask{}).First(&task, taskID))
	if err != nil {
		flog.Error("[mq] ai diagnosis task query failed", zap.Error(err))
		a.nack()
		return
	}

	if taskTx.RowsAffected == 0 {
		a.ack()
		return
	}

	if task.Status != bizstatus.AIDiagnoseTaskSubmitted && task.Status != bizstatus.AIDiagnoseTaskServerQueueing && task.IsTimeoutWait == 0 {
		a.ack()
		return
	}

	if task.IsTimeoutWait == 1 {
		err = fit.PG.Model(&task).Updates(map[string]interface{}{"is_timeout_wait": 0}).Error
		if err != nil {
			flog.Error("update task failed", zap.Uint("taskId", task.ID), zap.Error(err))
		}
	}

	err = fit.PG.Model(&task).Updates(map[string]interface{}{
		"status":                  bizstatus.AIDiagnoseTaskClientQueueing,
		"client_queue_start_time": time.Now(),
	}).Error
	if err != nil {
		flog.Error("[mq] ai diagnosis task queue update failed", zap.Error(err))
		a.nack()
		return
	}

	questionPrompt, err := fit.RDB.HGet(context.Background(), geoRediskeys.AIDiagnosisPromptsKey(taskID), "question").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("[redis] get ai diagnosis question prompt failed", zap.Int64("taskId", taskID), zap.Error(err))
		a.nack()
		return
	}
	if questionPrompt == "" {
		flog.Error("[redis] ai diagnosis question prompt not found, cancelling task", zap.Int64("taskId", taskID))
		a.CancelTask(uint(taskID), "任务提示词缓存丢失，已自动取消")
		return
	}

	conn, err := frpc.NewClient("online")
	if err != nil {
		flog.Error("[rpc] connect online service failed", zap.Error(err))
		time.Sleep(5 * time.Second)
		a.nack()
		return
	}
	defer conn.Close()

	deviceClient := onlinepb.NewDeviceClient(conn)
	resp, err := deviceClient.GetIdleDevice(context.Background(), &onlinepb.GetIdleDeviceRequest{})
	if err != nil {
		flog.Error("[rpc] get idle device failed", zap.Error(err))
		time.Sleep(5 * time.Second)
		a.nack()
		return
	}

	env.Then(env.Development, func() {
		fmt.Println("获取到可用设备", taskID, resp.Available, resp.DeviceCode)
	})

	if !resp.Available {
		a.CancelTask(task.ID, "暂无可用的系统设备为你提供服务，已取消任务")
		return
	}

	aiDurationSec := time.Now().Unix()

	ch := RegisterPendingTask(uint(taskID))
	defer RemovePendingTask(uint(taskID))

	timeout := time.Now().Add(5 * time.Minute)
	sendRes, err := deviceClient.SendDeviceRequest(context.Background(), &onlinepb.SendDeviceRequestRequest{
		DeviceCode: resp.DeviceCode,
		Action:     "get_new_diagnosis_task_id",
		Data:       fit.H{"task_id": taskID, "timeout": timeout.Unix() - 2}.ToString(),
	})
	if err != nil {
		flog.Error("[rpc] send device request failed", zap.Error(err))
		a.nack()
		return
	}

	var sendResV map[string]interface{}
	if err = json.Unmarshal([]byte(sendRes.Data), &sendResV); err != nil {
		flog.Error("[mq] ai diagnosis task queue unmarshal failed", zap.Error(err))
		a.ack()
		return
	}

	success, ok := sendResV["success"].(bool)
	if !ok || !success {
		if !success {
			time.Sleep(20 * time.Second)
		}
		a.nack()
		return
	}

	results := make(map[string][]types.AIDiagnosisAcceptDataContent)
	timeoutCh := time.After(50 * time.Minute)

	err = fit.PG.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status NOT IN ?", task.ID, []bizstatus.AIDiagnoseTaskStatus{
		bizstatus.AIDiagnoseTaskCancelled,
		bizstatus.AIDiagnoseTaskFailed,
		bizstatus.AIDiagnoseTaskCompleted,
	}).Updates(map[string]interface{}{"status": bizstatus.AIDiagnoseTaskProcessing, "task_start_time": time.Now()}).Error
	if err != nil {
		flog.Error("update task failed", zap.Int64("taskId", taskID), zap.Error(err))
	}

	for {
		select {
		case data := <-ch:
			var acceptData types.AIDiagnosisAcceptData
			if err = json.Unmarshal(data, &acceptData); err != nil {
				flog.Error("[mq] ai diagnosis task queue unmarshal failed", zap.Error(err))
				a.nack()
				return
			}

			if acceptData.Type == "init" {
				_, err = deviceClient.NotifyDevice(context.Background(), &onlinepb.NotifyDeviceRequest{
					DeviceCode: resp.DeviceCode,
					Action:     "run_ai_diagnosis",
					Data:       fit.H{"task_id": taskID, "question": questionPrompt, "ai_platforms": task.AiPlatforms}.ToString(),
				})
				if err != nil {
					flog.Error("[rpc] notify device failed", zap.Error(err))
					_, err = deviceClient.NotifyDevice(context.Background(), &onlinepb.NotifyDeviceRequest{DeviceCode: resp.DeviceCode, Action: "close_ai_diagnosis", Data: strconv.FormatInt(taskID, 10)})
					if err != nil {
						flog.Error("[rpc] notify device failed", zap.Error(err))
					}
					time.Sleep(5 * time.Second)
					a.nack()
					return
				}
				continue
			}

			if acceptData.Type == "result" {
				var content []types.AIDiagnosisAcceptDataContent
				if err = json.Unmarshal([]byte(acceptData.Data), &content); err != nil {
					flog.Error("[mq] ai diagnosis task queue unmarshal failed", zap.Error(err))
					a.ack()
					continue
				}

				results[acceptData.Name] = content
				if !acceptData.Finish {
					err = fit.PG.Model(&task).Updates(map[string]interface{}{"current_progress": gorm.Expr("current_progress + ?", 1)}).Error
					if err != nil {
						flog.Error("[mq] ai diagnosis task queue update failed", zap.Error(err))
					}
					continue
				}

				go NewAIDiagnosisTaskLogic(task.ID).ProcessAIDiagnosisTaskResult(task, results, questionPrompt, aiDurationSec)
			}

			a.ack()
			return
		case <-timeoutCh:
			env.Then(env.Development, func() {
				fmt.Println("等待设备回调超时", taskID)
			})
			err = fit.PG.Model(&task).Updates(map[string]interface{}{"is_timeout_wait": 1}).Error
			if err != nil {
				flog.Error("update task failed", zap.Uint("taskId", task.ID), zap.Error(err))
			}

			a.nack()
			return
		}
	}
}

func (a *AIDiagnosisLogic) CancelTask(taskID uint, reason string) {
	var task models.AIDiagnoseTask
	if err := fit.HandleGormQueryError(fit.PG.Select("id, user_id, tenant_id, user_platform_id, name, consumption_amount, status").First(&task, taskID).Error); err != nil {
		flog.Error("[mq] cancel task: query task failed", zap.Uint("taskId", taskID), zap.Error(err))
		a.nack()
		return
	}

	if task.ID == 0 || task.Status == bizstatus.AIDiagnoseTaskCancelled || task.Status == bizstatus.AIDiagnoseTaskFailed || task.Status == bizstatus.AIDiagnoseTaskCompleted {
		a.ack()
		return
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[mq] cancel task: connect user service failed", zap.Uint("taskId", taskID), zap.Error(err))
		a.nack()
		return
	}
	defer conn.Close()

	err = fit.PG.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status IN ?", task.ID, []bizstatus.AIDiagnoseTaskStatus{
			bizstatus.AIDiagnoseTaskSubmitted,
			bizstatus.AIDiagnoseTaskServerQueueing,
			bizstatus.AIDiagnoseTaskClientQueueing,
			bizstatus.AIDiagnoseTaskProcessing,
			bizstatus.AIDiagnoseGenerateReportProcessing,
		}).Updates(map[string]interface{}{
			"status":           bizstatus.AIDiagnoseTaskFailed,
			"exception_stage":  2,
			"exception_reason": reason,
			"finish_time":      time.Now(),
		})
		if result.Error != nil {
			flog.Error("[mq] cancel task: update task failed", zap.Uint("taskId", taskID), zap.Error(result.Error))
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
		if err := payer.ReturnPreDeduct(context.Background(), conn, task.ConsumptionAmount, fmt.Sprintf("AI诊断任务失败退回-%s", task.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); err != nil {
			flog.Error("[mq] cancel task: return pre-deduct failed", zap.Uint("taskId", taskID), zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("[mq] cancel task: transaction failed, need manual fix",
			zap.Uint("taskId", taskID),
			zap.Uint("userId", task.UserID),
			zap.Float64("amount", task.ConsumptionAmount),
			zap.Error(err))
		a.nack()
		return
	}

	a.ack()
}

type AIDiagnosisTaskLogic struct {
	TaskId uint
}

func NewAIDiagnosisTaskLogic(taskId uint) *AIDiagnosisTaskLogic {
	return &AIDiagnosisTaskLogic{TaskId: taskId}
}

func (h *AIDiagnosisTaskLogic) cancelOrderAndRefund(reason string, exceptionStage uint8) error {
	var task models.AIDiagnoseTask
	if err := fit.HandleGormQueryError(fit.PG.Select("id, user_id, tenant_id, user_platform_id, name, consumption_amount, status").First(&task, h.TaskId).Error); err != nil {
		flog.Error("cancel task: query task failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
		return err
	}

	if task.ID == 0 || task.Status == bizstatus.AIDiagnoseTaskCancelled || task.Status == bizstatus.AIDiagnoseTaskFailed || task.Status == bizstatus.AIDiagnoseTaskCompleted {
		return nil
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("cancel task: connect user service failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
		return err
	}
	defer conn.Close()

	err = fit.PG.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status IN ?", task.ID, []bizstatus.AIDiagnoseTaskStatus{
			bizstatus.AIDiagnoseTaskSubmitted,
			bizstatus.AIDiagnoseTaskServerQueueing,
			bizstatus.AIDiagnoseTaskClientQueueing,
			bizstatus.AIDiagnoseTaskProcessing,
			bizstatus.AIDiagnoseGenerateReportProcessing,
		}).Updates(map[string]interface{}{
			"status":           bizstatus.AIDiagnoseTaskFailed,
			"exception_stage":  exceptionStage,
			"exception_reason": reason,
			"finish_time":      time.Now(),
		})
		if result.Error != nil {
			flog.Error("cancel task: update task failed", zap.Uint("taskId", h.TaskId), zap.Error(result.Error))
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
		if err := payer.ReturnPreDeduct(context.Background(), conn, task.ConsumptionAmount, fmt.Sprintf("AI诊断任务失败退回-%s", task.Name), "ai_diagnose_task", strconv.Itoa(int(task.ID))); err != nil {
			flog.Error("cancel task: return pre-deduct failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("cancel task: transaction failed, need manual fix",
			zap.Uint("taskId", h.TaskId),
			zap.Uint("userId", task.UserID),
			zap.Float64("amount", task.ConsumptionAmount),
			zap.Error(err))
		return err
	}

	return nil
}

const diagnosisDirectAngle = "品牌直问"

const diagnosisModelTimeout = 30 * time.Minute

func isDiagnosisRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "429 Too Many Requests") ||
		strings.Contains(message, "rate_limit_error") ||
		strings.Contains(message, `"code":"1302"`)
}

func (h *AIDiagnosisTaskLogic) ProcessAIDiagnosisTaskResult(task models.AIDiagnoseTask, results map[string][]types.AIDiagnosisAcceptDataContent, questionPrompt string, aiDurationSec int64) {
	env.Then(env.Development, func() {
		resultsStr, _ := json.Marshal(&results)
		fmt.Println("处理任务结果", task.ID, string(resultsStr))
	})

	var generatedQuestions []models.DiagnosisReportGeneratedQuestion
	var sourceQuestions map[string]interface{}
	if err := json.Unmarshal([]byte(questionPrompt), &sourceQuestions); err != nil {
		flog.Error("[mq] process task result: unmarshal question prompt failed", zap.Error(err))
	} else {
		q, ok := sourceQuestions["questions"].([]interface{})
		if ok {
			for _, item := range q {
				var question models.DiagnosisReportGeneratedQuestion
				itemStr, _ := json.Marshal(item)
				if err = json.Unmarshal(itemStr, &question); err != nil {
					flog.Error("process task result: unmarshal question failed", zap.Error(err))
					continue
				}
				generatedQuestions = append(generatedQuestions, question)
			}
		}
	}

	sourceResponses := make(map[string]string)
	for key, item := range results {
		marshal, err := json.Marshal(item)
		if err != nil {
			flog.Error("process task result: marshal result failed", zap.Error(err))
		} else {
			sourceResponses[key] = string(marshal)
		}
	}

	directContents := make([]types.AIDiagnosisDirectQuestionContent, 0)
	for platform, contents := range results {
		for _, content := range contents {
			if content.Input.Angle != diagnosisDirectAngle {
				continue
			}
			directContents = append(directContents, types.AIDiagnosisDirectQuestionContent{
				Platform:     platform,
				Question:     content.Input.Question,
				Answer:       content.Output.Content,
				UserScenario: content.Input.UserScenario,
				AiHasSearch:  content.Output.HasSearch,
			})
		}
	}
	sort.Slice(directContents, func(i, j int) bool {
		return directContents[i].Platform < directContents[j].Platform
	})

	doc := models.DiagnosisReportDocument{
		ReportId:            uuidutil.GenerateShort22(),
		TaskId:              task.ID,
		BrandName:           task.Name,
		CityCode:            task.CityCode,
		CityName:            task.CityName,
		IndustryKeywords:    strings.Split(task.IndustryKeywords, ","),
		Status:              "processing",
		AiPlatforms:         strings.Split(task.AiPlatforms, ","),
		CreatedAt:           &task.CreatedAt,
		FinishedAt:          nil,
		AiDurationSec:       time.Now().Unix() - aiDurationSec,
		AiRawResponses:      sourceResponses,
		BrandMentionCount:   0,
		BrandMentionRate:    0,
		BrandAvgPosition:    0,
		BrandFirstCount:     0,
		BrandTop3Count:      0,
		ContextDistribution: nil,
		Answers:             nil,
		Competitors:         nil,
		PlatformSummary:     nil,
		AngleSummary:        nil,
		PreviousComparison:  nil,
		GeneratedQuestions:  generatedQuestions,
	}
	var skipped bool
	err := retry.Do(func() error {
		return fit.PG.Transaction(func(tx *gorm.DB) error {
			// 只处理仍在采集中的任务，避免重复回调或取消后重新生成报告。
			result := tx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status = ?", task.ID, bizstatus.AIDiagnoseTaskProcessing).
				Update("status", bizstatus.AIDiagnoseGenerateReportProcessing)
			if result.Error != nil {
				return result.Error
			}
			skipped = result.RowsAffected == 0
			if skipped {
				return nil
			}
			return createDiagnosisReport(tx, doc, task.CreatedAt)
		})
	}, retry.Attempts(10))
	if err != nil {
		flog.Error("process task result: create diagnosis report failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
		_ = h.cancelOrderAndRefund("诊断结果保存失败", 4)
		return
	}
	if skipped {
		return
	}

	errHandle := func(reason string, exceptionStage uint8) {
		if refundErr := h.cancelOrderAndRefund(reason, exceptionStage); refundErr != nil {
			flog.Error("process task result: cancel diagnosis task failed", zap.Uint("taskId", task.ID), zap.Error(refundErr))
		}
		if err := markDiagnosisReportFailed(context.Background(), doc.ReportId); err != nil {
			flog.Error("process task result: update diagnosis report failed", zap.Uint("taskId", task.ID), zap.Error(err))
		}
	}

	isFailed := false
	partialErrHandle := func(platform, reason string, cause error) {
		flog.Error("process task result: platform analysis failed", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.String("reason", reason), zap.Error(cause))
		if !isFailed {
			isFailed = true
			if dbErr := fit.PG.Model(&task).Updates(map[string]interface{}{
				"exception_reason": "AI平台分析部分失败",
				"exception_stage":  5,
			}).Error; dbErr != nil {
				flog.Error("process task result: update diagnosis task failed", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.Error(dbErr))
			}
		}

		failure := fit.H{"name": platform, "reason": reason}.ToString()
		if err := appendDiagnosisPlatformFailure(context.Background(), doc.ReportId, failure); err != nil {
			flog.Error("process task result: update diagnosis report failed", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.Error(err))
		}
	}

	pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
	resultPromptResp, err := fit.RDB.HGet(context.Background(), pkey, "analyze_diagnostic_results_prompt").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		errHandle("get ai diagnosis result prompt failed", 3)
		flog.Error("process task result: get ai diagnosis result prompt failed", zap.Error(err))
		return
	}
	if resultPromptResp == "" {
		flog.Error("process task result: ai diagnosis result prompt template not configured")
		errHandle("ai diagnosis result prompt template not configured", 3)
		return
	}

	platforms := make([]string, 0, len(results))
	for platform := range results {
		platforms = append(platforms, platform)
	}
	sort.Strings(platforms)

	var totalAnswers int
	allPlatformResults := make([]types.PlatformAnalysisResult, 0, len(platforms))
	for _, platform := range platforms {
		contents := results[platform]
		var sb strings.Builder
		answerIndex := 0
		for _, content := range contents {
			if content.Input.Angle == diagnosisDirectAngle {
				continue
			}
			answerIndex++
			sb.WriteString(fmt.Sprintf("【回答%d】\n", answerIndex))
			sb.WriteString(fmt.Sprintf("问题：%s\n", content.Input.Question))
			sb.WriteString(fmt.Sprintf("角度：%s\n", content.Input.Angle))
			sb.WriteString(fmt.Sprintf("场景：%s\n", content.Input.UserScenario))
			sb.WriteString("AI回答：\n")
			sb.WriteString(strings.NewReplacer("{", "(", "}", ")").Replace(content.Output.Content))
			sb.WriteString("\n\n")
		}

		variables := map[string]any{
			"brand_aliases": task.Name,
			"brand_name":    task.Name,
			"ai_platforms":  platform,
		}
		template := prompt.FromMessages(schema.FString, schema.SystemMessage(resultPromptResp), schema.UserMessage("目标品牌：{brand_aliases} AI平台：{ai_platforms}\n"+sb.String()))
		messages, formatErr := template.Format(context.Background(), variables)
		if formatErr != nil {
			partialErrHandle(platform, "模版渲染失败", formatErr)
			continue
		}

		ml, modelErr := model.GetMasterModel()
		if modelErr != nil {
			partialErrHandle(platform, "获取大模型实例失败", modelErr)
			continue
		}

		const maxAttempts = 8
		const maxDelay = 5 * time.Minute
		delay := 5 * time.Second
		var msgResp *schema.Message
		var generateErr error
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			generateCtx, generateCancel := context.WithTimeout(context.Background(), diagnosisModelTimeout)
			msgResp, generateErr = ml.Generate(generateCtx, messages)
			generateCancel()
			addDiagnosisTokenCount(task.ID, msgResp)
			if generateErr == nil {
				break
			}
			if !isDiagnosisRateLimitError(generateErr) || attempt == maxAttempts {
				flog.Error("process task result: generate platform analysis failed", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.Int("attempt", attempt), zap.Error(generateErr))
				break
			}
			flog.Warn("process task result: model rate limited, retrying", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.Int("attempt", attempt), zap.Error(generateErr))
			wait := delay + time.Duration(rand.Int63n(int64(delay/5)+1))
			if wait > maxDelay {
				wait = maxDelay
			}
			time.Sleep(wait)
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
		}
		if generateErr != nil {
			reason := "调用大模型失败"
			if isDiagnosisRateLimitError(generateErr) {
				reason = "模型限流重试耗尽"
			}
			partialErrHandle(platform, reason, generateErr)
			continue
		}
		if msgResp == nil {
			partialErrHandle(platform, "大模型返回空消息", errors.New("empty model response"))
			continue
		}

		raw := extractJSONObject(msgResp.Content)
		env.Then(env.Development, func() {
			fmt.Println("【", platform, "】原始回复:", raw)
		})

		var platformAnalysisResult types.PlatformAnalysisResult
		if parseErr := json.Unmarshal([]byte(raw), &platformAnalysisResult); parseErr != nil {
			partialErrHandle(platform, "解析大模型回复失败", parseErr)
			flog.Error("process task result: parse ai diagnosis result failed", zap.Uint("taskId", task.ID), zap.String("platform", platform), zap.String("raw", raw))
			continue
		}
		if platformAnalysisResult.Platform != platform {
			partialErrHandle(platform, "大模型返回的平台不匹配", fmt.Errorf("returned platform %q", platformAnalysisResult.Platform))
			continue
		}
		validAnswers := 0
		for _, answer := range platformAnalysisResult.Answers {
			if answer.Angle != diagnosisDirectAngle {
				validAnswers++
			}
		}
		if validAnswers == 0 {
			partialErrHandle(platform, "大模型未返回常规回答", errors.New("no regular answers in platform analysis"))
			continue
		}

		allPlatformResults = append(allPlatformResults, platformAnalysisResult)
		env.Then(env.Development, func() {
			fmt.Println("【", platform, "】完成，数据如下", platformAnalysisResult)
		})
	}

	if len(allPlatformResults) == 0 {
		_ = h.cancelOrderAndRefund("所有AI平台分析均失败", 4)
		return
	}

	env.Then(env.Development, func() {
		fmt.Println("收集所有成功的平台分析结果，共", len(allPlatformResults), "个平台")
	})

	type competitorAggData struct {
		count         int
		positionSum   float64
		positionCount int
		platforms     map[string]bool
		angles        map[string]bool
	}

	type angleAggData struct {
		question              string
		total                 int
		mentionedCount        int
		mentionedPlatforms    map[string]bool
		notMentionedPlatforms map[string]bool
	}

	var (
		allAnswers         []models.DiagnosisReportAnswer
		referenceInputs    []types.DiagnosisReferenceEnrichmentInput
		contextDist        models.DiagnosisReportContextDistribution
		competitorMap      = make(map[string]*competitorAggData)
		angleMap           = make(map[string]*angleAggData)
		platformSummaries  []models.DiagnosisReportPlatformSummary
		totalMentionCount  int
		totalPositionSum   float64
		totalPositionCount int
		firstCount         int
		top3Count          int
	)

	for _, pr := range allPlatformResults {
		platform := pr.Platform
		rawContents, hasRaw := results[platform]

		platformTotal := 0
		platformMentioned := 0

		for _, ans := range pr.Answers {
			if ans.Angle == diagnosisDirectAngle {
				continue
			}

			totalAnswers++
			platformTotal++
			answer := models.DiagnosisReportAnswer{
				Platform:             platform,
				Question:             ans.Question,
				Angle:                ans.Angle,
				Sequence:             ans.Sequence,
				Mentioned:            ans.Mentioned,
				MentionPosition:      ans.MentionPosition,
				MentionedBrands:      ans.MentionedBrands,
				MentionedBrandsCount: ans.MentionedBrandsCount,
				CompetitorBrands:     ans.CompetitorBrands,
			}

			if ans.MentionContextType != nil {
				answer.MentionContextType = *ans.MentionContextType
			}
			if ans.MentionContextQuote != nil {
				answer.MentionContextQuote = *ans.MentionContextQuote
			}
			if ans.MentionDescription != nil {
				answer.MentionDescription = *ans.MentionDescription
			}

			if hasRaw && ans.Sequence > 0 && ans.Sequence <= len(rawContents) {
				rawItem := rawContents[ans.Sequence-1]
				answer.UserScenario = rawItem.Input.UserScenario
				answer.AiHasSearch = rawItem.Output.HasSearch
				if candidates := diagnosisReferenceCandidates(rawItem.Output.SearchResults); len(candidates) > 0 {
					referenceInputs = append(referenceInputs, types.DiagnosisReferenceEnrichmentInput{
						Platform:      platform,
						Sequence:      ans.Sequence,
						Question:      rawItem.Input.Question,
						Content:       rawItem.Output.Content,
						AllowedBrands: ans.MentionedBrands,
						Candidates:    candidates,
					})
				}
			}

			allAnswers = append(allAnswers, answer)
			if ans.Mentioned {
				totalMentionCount++
				platformMentioned++
				if ans.MentionPosition != nil {
					totalPositionSum += float64(*ans.MentionPosition)
					totalPositionCount++
					if *ans.MentionPosition == 1 {
						firstCount++
					}
					if *ans.MentionPosition <= 3 {
						top3Count++
					}
				}

				if ans.MentionContextType != nil {
					switch *ans.MentionContextType {
					case "focus":
						contextDist.Focus++
					case "normal":
						contextDist.Normal++
					case "brief":
						contextDist.Brief++
					case "negative":
						contextDist.Negative++
					}
				}
			} else {
				contextDist.NotMentioned++
			}

			for idx, comp := range ans.CompetitorBrands {
				if _, ok := competitorMap[comp]; !ok {
					competitorMap[comp] = &competitorAggData{
						platforms: make(map[string]bool),
						angles:    make(map[string]bool),
					}
				}
				competitorMap[comp].count++
				competitorMap[comp].platforms[platform] = true
				competitorMap[comp].angles[ans.Angle] = true
				for i, b := range ans.MentionedBrands {
					if b == comp {
						competitorMap[comp].positionSum += float64(i + 1)
						competitorMap[comp].positionCount++
						break
					}
				}
				_ = idx
			}

			if _, ok := angleMap[ans.Angle]; !ok {
				angleMap[ans.Angle] = &angleAggData{
					question:              ans.Question,
					mentionedPlatforms:    make(map[string]bool),
					notMentionedPlatforms: make(map[string]bool),
				}
			}
			angleMap[ans.Angle].total++
			if ans.Mentioned {
				angleMap[ans.Angle].mentionedCount++
				angleMap[ans.Angle].mentionedPlatforms[platform] = true
			} else {
				angleMap[ans.Angle].notMentionedPlatforms[platform] = true
			}
		}

		ps := models.DiagnosisReportPlatformSummary{
			Platform:       platform,
			Total:          platformTotal,
			MentionedCount: platformMentioned,
			TopCompetitors: pr.PlatformSummary.TopCompetitors,
		}
		if pr.PlatformSummary.MentionRate != nil {
			ps.MentionRate = fmt.Sprintf("%v", pr.PlatformSummary.MentionRate)
		}
		if pr.PlatformSummary.AvgPosition != nil {
			ps.AvgPosition = fmt.Sprintf("%v", pr.PlatformSummary.AvgPosition)
		}
		platformSummaries = append(platformSummaries, ps)
	}

	brandMentionRate := float64(0)
	if totalAnswers > 0 {
		brandMentionRate, _ = decimal.NewFromFloat(float64(totalMentionCount)).Div(decimal.NewFromInt(int64(totalAnswers))).Mul(decimal.NewFromInt(100)).Round(1).Float64()
	}
	brandAvgPosition := float64(0)
	if totalPositionCount > 0 {
		brandAvgPosition, _ = decimal.NewFromFloat(totalPositionSum).Div(decimal.NewFromInt(int64(totalPositionCount))).Round(1).Float64()
	}

	var competitors []models.DiagnosisReportCompetitor
	for name, agg := range competitorMap {
		var platforms, angles []string
		for p := range agg.platforms {
			platforms = append(platforms, p)
		}
		for a := range agg.angles {
			angles = append(angles, a)
		}
		avgPosition := float64(0)
		if agg.positionCount > 0 {
			avgPosition = decimal.NewFromFloat(agg.positionSum).Div(decimal.NewFromInt(int64(agg.positionCount))).Round(1).InexactFloat64()
		}
		competitors = append(competitors, models.DiagnosisReportCompetitor{
			Brand:              name,
			MentionedCount:     agg.count,
			MentionRate:        decimal.NewFromInt(int64(agg.count)).Div(decimal.NewFromInt(int64(totalAnswers))).Mul(decimal.NewFromInt(100)).Round(1).InexactFloat64(),
			AvgPosition:        avgPosition,
			MentionedPlatforms: platforms,
			MentionedAngles:    angles,
		})
	}
	sort.Slice(competitors, func(i, j int) bool {
		return competitors[i].MentionedCount > competitors[j].MentionedCount
	})

	var angleSummaries []models.DiagnosisReportAngleSummary
	for angleName, agg := range angleMap {
		var mentionedPlat, notMentionedPlat []string
		for p := range agg.mentionedPlatforms {
			mentionedPlat = append(mentionedPlat, p)
		}
		for p := range agg.notMentionedPlatforms {
			notMentionedPlat = append(notMentionedPlat, p)
		}
		rate := float64(0)
		if agg.total > 0 {
			rate = decimal.NewFromInt(int64(agg.mentionedCount)).Div(decimal.NewFromInt(int64(agg.total))).Mul(decimal.NewFromInt(100)).Round(1).InexactFloat64()
		}
		angleSummaries = append(angleSummaries, models.DiagnosisReportAngleSummary{
			Angle:                 angleName,
			Question:              agg.question,
			Total:                 agg.total,
			MentionedCount:        agg.mentionedCount,
			MentionRate:           rate,
			MentionedPlatforms:    mentionedPlat,
			NotMentionedPlatforms: notMentionedPlat,
		})
	}
	sort.Slice(angleSummaries, func(i, j int) bool {
		return angleSummaries[i].Angle < angleSummaries[j].Angle
	})

	env.Then(env.Development, func() {
		fmt.Println("聚合计算完成，共", len(allPlatformResults), "个平台，共", len(allAnswers), "条回答")
	})

	err = patchDiagnosisReport(context.Background(), doc.ReportId, map[string]any{
		"finished_at":          time.Now(),
		"brand_mention_count":  totalMentionCount,
		"brand_mention_rate":   brandMentionRate,
		"brand_avg_position":   brandAvgPosition,
		"brand_first_count":    firstCount,
		"brand_top3_count":     top3Count,
		"context_distribution": contextDist,
		"answers":              allAnswers,
		"competitors":          competitors,
		"platform_summary":     platformSummaries,
		"angle_summary":        angleSummaries,
		"ai_analysis":          allPlatformResults,
		"total_answers":        totalAnswers,
	})
	if err != nil {
		flog.Error("update diagnosis report failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
		_ = h.cancelOrderAndRefund("诊断结果保存失败", 4)
		return
	}

	coreInput := buildDiagnosisCoreInput(doc.BrandName, doc.IndustryKeywords, doc.AiPlatforms, generatedQuestions, allPlatformResults, results)
	h.AnalyzeAllPlatforms(doc.BrandName, task.CityCode, task.CityName, doc.ReportId, h.TaskId, allPlatformResults, referenceInputs, directContents, coreInput)
}

func (h *AIDiagnosisTaskLogic) AnalyzeAllPlatforms(brandName string, cityCode int64, cityName string, docId string, taskId uint, allPlatformResults []types.PlatformAnalysisResult, referenceInputs []types.DiagnosisReferenceEnrichmentInput, directContents []types.AIDiagnosisDirectQuestionContent, coreInput diagnosisCoreInput) {
	analyzeFailedHandle := func(msg string, exceptionStage uint8) {
		if refundErr := h.cancelOrderAndRefund(msg, exceptionStage); refundErr != nil {
			flog.Error("process task result: cancel diagnosis task failed", zap.Uint("taskId", taskId), zap.Error(refundErr))
		}

		if err := markDiagnosisReportFailed(context.Background(), docId); err != nil {
			flog.Error("update diagnosis report failed", zap.Uint("taskId", taskId), zap.Error(err))
		}
	}

	pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
	resultPromptResp, err := fit.RDB.HGet(context.Background(), pkey, "cross_platform_deep_analysis_prompt").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("process task result: get ai diagnosis result prompt failed", zap.Error(err))
		analyzeFailedHandle("获取跨平台深度分析提示词模板失败", 6)
		return
	}
	if resultPromptResp == "" {
		flog.Error("ai diagnosis result prompt template not configured")
		analyzeFailedHandle("获取跨平台深度分析提示词模板失败", 6)
		return
	}

	variables := map[string]any{
		"brand_name":     brandName,
		"city_analysis":  diagnosistask.CityAnalysisPromptRule(cityCode, cityName),
		"platforms_data": allPlatformResults,
	}

	template := prompt.FromMessages(schema.FString, schema.SystemMessage(resultPromptResp), schema.UserMessage("以下是各AI平台的结构化分析结果：\n{platforms_data}"))
	messages, err := template.Format(context.Background(), variables)
	if err != nil {
		flog.Error("process task result: format prompt failed", zap.Error(err))
		analyzeFailedHandle("格式化跨平台深度分析提示词失败", 7)
		return
	}

	ml, err := model.GetMasterModel()
	if err != nil {
		flog.Error("process task result: get master model failed", zap.Error(err))
		analyzeFailedHandle("跨平台深度分析调用大模型失败", 8)
		return
	}

	generateCtx, generateCancel := context.WithTimeout(context.Background(), diagnosisModelTimeout)
	msgResp, err := ml.Generate(generateCtx, messages)
	generateCancel()
	addDiagnosisTokenCount(taskId, msgResp)
	if err != nil {
		flog.Error("process task result: generate message failed", zap.Error(err))
		analyzeFailedHandle("跨平台深度分析调用大模型失败", 8)
		return
	}

	raw := extractJSONObject(msgResp.Content)
	env.Then(env.Development, func() {
		fmt.Println("【跨平台深度分析】原始回复:", raw)
	})

	var result map[string]interface{}
	err = json.Unmarshal([]byte(raw), &result)
	if err != nil {
		flog.Error("process task result: unmarshal json failed", zap.Error(err))
		analyzeFailedHandle("解析跨平台深度分析结果失败", 9)
		return
	}

	doc := map[string]interface{}{
		"status":                "completed",
		"finished_at":           time.Now(),
		"core_diagnosis_status": "pending",
	}

	brandGapAnalysisRes, ok := result["brand_gap_analysis"]
	if ok {
		brandGapAnalysisJson, _ := json.Marshal(brandGapAnalysisRes)
		var brandGapAnalysis models.DiagnosisReportBrandGapAnalysis
		err = json.Unmarshal(brandGapAnalysisJson, &brandGapAnalysis)
		if err != nil {
			flog.Error("process task result: unmarshal json failed", zap.Error(err))
		} else {
			doc["brand_gap_analysis"] = brandGapAnalysis
		}
	}

	platformInsightsRes, ok := result["platform_insights"]
	if ok {
		platformInsightsJson, _ := json.Marshal(platformInsightsRes)
		var platformInsights []models.DiagnosisReportPlatformInsight
		if err = json.Unmarshal(platformInsightsJson, &platformInsights); err != nil {
			flog.Error("process task result: unmarshal json failed", zap.Error(err))
		} else {
			doc["platform_insights"] = platformInsights
		}
	}

	executiveSummaryRes, ok := result["executive_summary"]
	if ok {
		executiveSummaryJson, _ := json.Marshal(executiveSummaryRes)
		var executiveSummary models.DiagnosisReportExecutiveSummary
		if err = json.Unmarshal(executiveSummaryJson, &executiveSummary); err != nil {
			flog.Error("process task result: unmarshal json failed", zap.Error(err))
		} else {
			doc["executive_summary"] = executiveSummary
		}
	}

	var competitorInsights []models.DiagnosisReportCompetitor
	competitorInsightsRes, ok := result["competitor_insights"]
	if ok {
		competitorInsightsJSON, _ := json.Marshal(competitorInsightsRes)
		if err = json.Unmarshal(competitorInsightsJSON, &competitorInsights); err != nil {
			flog.Error("process task result: unmarshal competitor_insights failed", zap.Error(err))
			competitorInsights = nil
		}
	}

	taskConcurrentlyFinalized := false
	err = retry.Do(func() error {
		now := time.Now()
		err = fit.PG.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.AIDiagnoseTask{}).Where("id = ? AND status = ?", taskId, bizstatus.AIDiagnoseGenerateReportProcessing).Updates(map[string]interface{}{"status": bizstatus.AIDiagnoseTaskCompleted, "finish_time": now})
			if result.Error != nil {
				flog.Error("update task status failed", zap.Uint("taskId", taskId), zap.Error(result.Error))
				return result.Error
			}
			if result.RowsAffected == 0 {
				taskConcurrentlyFinalized = true
				return nil
			}

			if err := saveDiagnosisSummary(tx, docId, doc, competitorInsights); err != nil {
				flog.Error("save diagnosis summary failed", zap.String("docId", docId), zap.Error(err))
				return err
			}
			return nil
		})
		if err != nil {
			flog.Error("update diagnosis report failed", zap.String("docId", docId), zap.Error(err))
			return err
		}

		return nil
	}, retry.Attempts(15))
	if err != nil {
		flog.Error("update diagnosis report failed", zap.String("docId", docId), zap.Error(err))
		_ = h.cancelOrderAndRefund("诊断结果保存失败", 4)
		return
	}
	if taskConcurrentlyFinalized {
		flog.Warn("task finalized concurrently, skip completing report", zap.Uint("taskId", taskId))
		return
	}

	h.ProcessRefund()

	fit.RDB.Del(context.Background(), geoRediskeys.AIDiagnosisPromptsKey(h.TaskId))

	updateDoc := map[string]interface{}{
		"ai_analysis": []interface{}{},
	}
	err = patchDiagnosisReport(context.Background(), docId, updateDoc)
	if err != nil {
		flog.Error("update diagnosis report failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
	}

	if len(directContents) > 0 {
		h.AnalyzeDirectQuestion(docId, taskId, brandName, directContents)
	}

	if len(referenceInputs) > 0 {
		go h.EnrichDiagnosisReferences(docId, taskId, referenceInputs)
	}

	h.AnalyzeDiagnosisCore(docId, taskId, coreInput)
}

func (h *AIDiagnosisTaskLogic) AnalyzeDirectQuestion(docID string, taskID uint, brandName string, contents []types.AIDiagnosisDirectQuestionContent) {
	defer func() {
		if recovered := recover(); recovered != nil {
			flog.Error("analyze diagnosis direct question panic", zap.Uint("taskId", taskID), zap.Any("recovered", recovered))
		}
	}()

	pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
	promptText, err := fit.RDB.HGet(context.Background(), pkey, "diagnosis_direct_question_analysis_prompt").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("get diagnosis direct question prompt failed", zap.Uint("taskId", taskID), zap.Error(err))
		return
	}
	if promptText == "" {
		flog.Error("diagnosis direct question prompt not configured", zap.Uint("taskId", taskID))
		return
	}

	template := prompt.FromMessages(schema.FString, schema.SystemMessage(promptText), schema.UserMessage("目标品牌：{brand_name}\n以下是各平台被直接问到该品牌的回答：\n{answers}"))
	messages, err := template.Format(context.Background(), map[string]any{
		"brand_name": brandName,
		"answers":    contents,
	})
	if err != nil {
		flog.Error("format diagnosis direct question prompt failed", zap.Uint("taskId", taskID), zap.Error(err))
		return
	}
	ml, err := model.GetMasterModel()
	if err != nil {
		flog.Error("get diagnosis direct question model failed", zap.Uint("taskId", taskID), zap.Error(err))
		return
	}
	var result types.DiagnosisDirectQuestionAnalysisResult
	generateMessages := messages
	for attempt := 0; attempt < 2; attempt++ {
		generateCtx, generateCancel := context.WithTimeout(context.Background(), diagnosisModelTimeout)
		message, generateErr := ml.Generate(generateCtx, generateMessages)
		generateCancel()
		addDiagnosisTokenCount(taskID, message)
		if generateErr != nil {
			flog.Error("generate diagnosis direct question failed", zap.Uint("taskId", taskID), zap.Error(generateErr))
			return
		}
		if message == nil {
			flog.Error("diagnosis direct question returned empty message", zap.Uint("taskId", taskID))
			return
		}
		result = types.DiagnosisDirectQuestionAnalysisResult{}
		parseErr := json.Unmarshal([]byte(extractJSONObject(message.Content)), &result)
		if parseErr == nil && len(result.Answers) > 0 {
			break
		}
		if attempt == 1 {
			if parseErr == nil {
				parseErr = errors.New("模型未返回任何平台结果")
			}
			flog.Error("parse diagnosis direct question failed", zap.Uint("taskId", taskID), zap.Error(parseErr))
			return
		}
		generateMessages = append(generateMessages, schema.AssistantMessage(message.Content, nil), schema.UserMessage("上次输出不是合法JSON或没有返回任何平台结果，请重新检查原始输入，修正后输出完整JSON，不添加解释。"))
	}

	contentMap := make(map[string]types.AIDiagnosisDirectQuestionContent, len(contents))
	for _, content := range contents {
		contentMap[content.Platform] = content
	}
	answers := make([]models.DiagnosisReportDirectQuestionAnswer, 0, len(result.Answers))
	var positiveCount, neutralCount, negativeCount int
	for _, item := range result.Answers {
		content, ok := contentMap[item.Platform]
		if !ok {
			continue
		}
		attitude := strings.TrimSpace(item.Attitude)
		answers = append(answers, models.DiagnosisReportDirectQuestionAnswer{
			Platform:         item.Platform,
			Question:         content.Question,
			UserScenario:     content.UserScenario,
			AiHasSearch:      content.AiHasSearch,
			Attitude:         attitude,
			Quote:            strings.TrimSpace(item.Quote),
			Evaluation:       strings.TrimSpace(item.Evaluation),
			CompetitorBrands: item.CompetitorBrands,
		})
		switch attitude {
		case "positive":
			positiveCount++
		case "neutral":
			neutralCount++
		case "negative":
			negativeCount++
		}
	}
	if len(answers) == 0 {
		return
	}
	sort.Slice(answers, func(i, j int) bool {
		return answers[i].Platform < answers[j].Platform
	})

	if err := patchDiagnosisReport(context.Background(), docID, map[string]any{
		"direct_question_analysis": models.DiagnosisReportDirectQuestionAnalysis{
			Answers:       answers,
			PositiveCount: positiveCount,
			NeutralCount:  neutralCount,
			NegativeCount: negativeCount,
		},
	}); err != nil {
		flog.Error("update diagnosis direct question analysis failed", zap.Uint("taskId", taskID), zap.Error(err))
	}
}

func (h *AIDiagnosisTaskLogic) ProcessRefund() {
	var task models.AIDiagnoseTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(fit.PG.Select("id,user_id,tenant_id,user_platform_id,name,status,consumption_amount").Model(&models.AIDiagnoseTask{}).First(&task, h.TaskId))
	if err != nil {
		flog.Error("ai diagnosis task query failed", zap.Error(err))
		return
	}

	if taskTx.RowsAffected == 0 {
		return
	}

	if task.Status != bizstatus.AIDiagnoseTaskCompleted {
		return
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return
	}
	defer conn.Close()

	err = retry.Do(func() error {
		err = fit.PG.Transaction(func(tx *gorm.DB) error {
			err = tx.Model(&task).Updates(map[string]interface{}{"is_settled": true, "settled_time": time.Now()}).Error
			if err != nil {
				flog.Error("update task status failed", zap.Uint("taskId", h.TaskId), zap.Error(err))
				return err
			}

			payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
			if err := payer.DeductFrozen(context.Background(), conn, task.ConsumptionAmount, fmt.Sprintf("AI诊断任务消耗-%s", task.Name), "ai_diagnose_task_finish", strconv.Itoa(int(task.ID))); err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
			return nil
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}
		return nil
	}, retry.Attempts(15))
	if err != nil {
		flog.Error("process refund failed", zap.Error(err))
	}
}

func extractJSONObject(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			s = strings.TrimSpace(s[nl+1:])
		}
		s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
	}
	if start := strings.IndexByte(s, '{'); start >= 0 {
		if end := strings.LastIndexByte(s, '}'); end > start {
			return s[start : end+1]
		}
	}
	return s
}

func addDiagnosisTokenCount(taskID uint, message *schema.Message) {
	if taskID == 0 || message == nil || message.ResponseMeta == nil || message.ResponseMeta.Usage == nil || message.ResponseMeta.Usage.TotalTokens <= 0 {
		return
	}
	if err := fit.PG.WithContext(context.Background()).Model(&models.AIDiagnoseTask{}).Where("id = ?", taskID).Update("total_token_count", gorm.Expr("total_token_count + ?", message.ResponseMeta.Usage.TotalTokens)).Error; err != nil {
		flog.Error("increment ai diagnosis token count failed", zap.Uint("taskId", taskID), zap.Error(err))
	}
}

func diagnosisReferenceCandidates(searchResults any) []types.DiagnosisReferenceSourceCandidate {
	if searchResults == nil {
		return nil
	}
	data, err := json.Marshal(searchResults)
	if err != nil {
		return nil
	}
	var items []map[string]any
	if err = json.Unmarshal(data, &items); err != nil {
		return nil
	}
	candidates := make([]types.DiagnosisReferenceSourceCandidate, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		title, _ := item["title"].(string)
		url, _ := item["url"].(string)
		title = strings.TrimSpace(title)
		url = strings.TrimSpace(url)
		if title == "" || url == "" {
			continue
		}
		key := title + "\n" + url
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		candidates = append(candidates, types.DiagnosisReferenceSourceCandidate{
			Index: len(candidates) + 1,
			Title: title,
			URL:   url,
		})
	}
	return candidates
}

func (h *AIDiagnosisTaskLogic) EnrichDiagnosisReferences(docID string, taskID uint, inputs []types.DiagnosisReferenceEnrichmentInput) {
	defer func() {
		if recovered := recover(); recovered != nil {
			flog.Error("enrich diagnosis references panic", zap.Uint("taskId", taskID), zap.Any("recovered", recovered))
		}
	}()

	ctx := context.Background()
	pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
	promptText, err := fit.RDB.HGet(ctx, pkey, "diagnosis_reference_enrichment_prompt").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("get diagnosis reference enrichment prompt failed", zap.Uint("taskId", taskID), zap.Error(err))
		return
	}
	if promptText == "" {
		flog.Error("diagnosis reference enrichment prompt not configured", zap.Uint("taskId", taskID))
		return
	}

	template := prompt.FromMessages(schema.FString, schema.SystemMessage(promptText), schema.UserMessage("以下是待整理的回答和各自的联网来源候选项：\n{answers}"))
	ml, err := model.GetMasterModel()
	if err != nil {
		flog.Error("get diagnosis reference enrichment model failed", zap.Uint("taskId", taskID), zap.Error(err))
		return
	}

	matchedAnswers := make([]types.DiagnosisReferenceEnrichmentAnswer, 0, len(inputs))
	var processBatch func(start, end int)
	processBatch = func(start, end int) {
		batch := inputs[start:end]
		maxAttempts := 1
		if len(batch) == 1 {
			maxAttempts = 2
		}
		var batchAnswers []types.DiagnosisReferenceEnrichmentAnswer
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			messages, formatErr := template.Format(ctx, map[string]any{"answers": batch})
			if formatErr != nil {
				flog.Error("format diagnosis reference enrichment prompt failed", zap.Uint("taskId", taskID), zap.Int("start", start), zap.Int("end", end), zap.Error(formatErr))
				break
			}
			generateCtx, generateCancel := context.WithTimeout(ctx, diagnosisModelTimeout)
			message, generateErr := ml.Generate(generateCtx, messages)
			generateCancel()
			addDiagnosisTokenCount(taskID, message)
			if generateErr != nil {
				flog.Error("generate diagnosis reference enrichment failed", zap.Uint("taskId", taskID), zap.Int("start", start), zap.Int("end", end), zap.Int("attempt", attempt), zap.Error(generateErr))
				continue
			}
			if message == nil {
				flog.Error("diagnosis reference enrichment returned empty message", zap.Uint("taskId", taskID), zap.Int("start", start), zap.Int("end", end), zap.Int("attempt", attempt))
				continue
			}
			var result types.DiagnosisReferenceEnrichmentResult
			parsed := extractJSONObject(message.Content)
			if parseErr := json.Unmarshal([]byte(parsed), &result); parseErr != nil || len(result.Answers) == 0 {
				fields := []zap.Field{zap.Uint("taskId", taskID), zap.Int("start", start), zap.Int("end", end), zap.Int("attempt", attempt), zap.Int("responseLength", len(message.Content)), zap.Int("jsonLength", len(parsed))}
				if parseErr != nil {
					fields = append(fields, zap.Error(parseErr))
				}
				if message.ResponseMeta != nil {
					fields = append(fields, zap.String("finishReason", message.ResponseMeta.FinishReason))
					if message.ResponseMeta.Usage != nil {
						fields = append(fields, zap.Int("completionTokens", message.ResponseMeta.Usage.CompletionTokens))
					}
				}
				flog.Error("parse diagnosis reference enrichment failed", fields...)
				continue
			}
			seen := make(map[string]struct{}, len(batch))
			for _, answer := range result.Answers {
				for _, input := range batch {
					if answer.Platform != input.Platform || answer.Sequence != input.Sequence {
						continue
					}
					key := input.Platform + "\n" + strconv.Itoa(input.Sequence)
					if _, exists := seen[key]; !exists {
						seen[key] = struct{}{}
						batchAnswers = append(batchAnswers, answer)
					}
					break
				}
			}
			if len(batchAnswers) == 0 {
				flog.Error("diagnosis reference enrichment returned no matching answers", zap.Uint("taskId", taskID), zap.Int("start", start), zap.Int("end", end), zap.Int("attempt", attempt))
				continue
			}
			break
		}
		matchedAnswers = append(matchedAnswers, batchAnswers...)
		if len(batchAnswers) == len(batch) {
			return
		}
		if len(batch) == 1 {
			flog.Error("diagnosis reference enrichment answer failed", zap.Uint("taskId", taskID), zap.String("platform", batch[0].Platform), zap.Int("sequence", batch[0].Sequence))
			return
		}
		if len(batchAnswers) > 0 {
			for i, input := range batch {
				found := false
				for _, answer := range batchAnswers {
					if input.Platform == answer.Platform && input.Sequence == answer.Sequence {
						found = true
						break
					}
				}
				if !found {
					processBatch(start+i, start+i+1)
				}
			}
			return
		}
		middle := start + len(batch)/2
		processBatch(start, middle)
		processBatch(middle, end)
	}
	for start := 0; start < len(inputs); start += 4 {
		end := start + 4
		if end > len(inputs) {
			end = len(inputs)
		}
		processBatch(start, end)
	}

	inputMap := make(map[string]types.DiagnosisReferenceEnrichmentInput, len(inputs))
	for _, input := range inputs {
		inputMap[input.Platform+"\n"+strconv.Itoa(input.Sequence)] = input
	}
	updates := make([]diagnosisAnswerSources, 0, len(matchedAnswers))
	for _, answer := range matchedAnswers {
		input, ok := inputMap[answer.Platform+"\n"+strconv.Itoa(answer.Sequence)]
		if !ok {
			continue
		}
		candidates := make(map[int]types.DiagnosisReferenceSourceCandidate, len(input.Candidates))
		for _, candidate := range input.Candidates {
			candidates[candidate.Index] = candidate
		}
		allowedBrands := make(map[string]struct{}, len(input.AllowedBrands))
		for _, brand := range input.AllowedBrands {
			brand = strings.TrimSpace(brand)
			if brand != "" {
				allowedBrands[brand] = struct{}{}
			}
		}
		sources := make([]models.DiagnosisReportAnswerSource, 0, len(answer.Sources))
		seenSources := make(map[int]struct{}, len(answer.Sources))
		for _, item := range answer.Sources {
			candidate, ok := candidates[item.SourceIndex]
			if !ok || item.SourceIndex <= 0 {
				continue
			}
			if _, duplicated := seenSources[item.SourceIndex]; duplicated {
				continue
			}
			seenSources[item.SourceIndex] = struct{}{}

			linkedBrands := make([]string, 0, len(item.LinkedBrands))
			seenBrands := make(map[string]struct{}, len(item.LinkedBrands))
			for _, brand := range item.LinkedBrands {
				brand = strings.TrimSpace(brand)
				if _, allowed := allowedBrands[brand]; !allowed {
					continue
				}
				if _, duplicated := seenBrands[brand]; duplicated {
					continue
				}
				seenBrands[brand] = struct{}{}
				linkedBrands = append(linkedBrands, brand)
			}
			sources = append(sources, models.DiagnosisReportAnswerSource{Title: candidate.Title, URL: candidate.URL, LinkedBrands: linkedBrands})
		}
		updates = append(updates, diagnosisAnswerSources{Platform: answer.Platform, Sequence: answer.Sequence, Sources: sources})
	}
	if len(updates) == 0 {
		return
	}

	if err := saveDiagnosisReferenceSources(ctx, docID, updates); err != nil {
		flog.Error("update diagnosis reference sources failed", zap.Uint("taskId", taskID), zap.Error(err))
	}
}
