package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	rabbitmqtypes "sourcebuild.cn/code/microservices/geo/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

const (
	aiDiagnoseOptimizeReportBizType   = "ai_diagnose_optimize_report"
	aiDiagnoseOptimizeReportPromptKey = "ai_diagnose_optimize_report_prompt"
	aiDiagnoseOptimizeReportLease     = 5 * time.Minute
)

type aiDiagnoseOptimizeReportMessage struct {
	ReportID uint `json:"report_id"`
}

type aiDiagnoseOptimizeReportTerminalError struct {
	err error
}

func (e aiDiagnoseOptimizeReportTerminalError) Error() string {
	return e.err.Error()
}

type AIDiagnoseOptimizeReportLogic struct {
	msg      amqp091.Delivery
	reportID uint
}

func NewAIDiagnoseOptimizeReportLogic(msg amqp091.Delivery, data []byte) (*AIDiagnoseOptimizeReportLogic, error) {
	var payload aiDiagnoseOptimizeReportMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.ReportID == 0 {
		return nil, fmt.Errorf("优化报告id不能为空")
	}
	return &AIDiagnoseOptimizeReportLogic{msg: msg, reportID: payload.ReportID}, nil
}

func (a *AIDiagnoseOptimizeReportLogic) Handle() {
	for {
		report, checkpoint, task, acquired, err := a.claimNextTask()
		if err != nil {
			flog.Error("[mq] claim ai diagnose optimize report task failed", zap.Uint("report_id", a.reportID), zap.Error(err))
			a.nack()
			return
		}
		if !acquired {
			a.ack()
			return
		}

		var raw string
		var promptTokens, completionTokens, totalTokens int
		if task == nil {
			checkpoint, promptTokens, completionTokens, totalTokens, err = a.generateBlueprint(report)
		} else {
			raw, promptTokens, completionTokens, totalTokens, err = a.generateTask(report, checkpoint, *task)
		}
		if err != nil {
			flog.Error("[mq] generate ai diagnose optimize report failed", zap.Uint("report_id", report.ID), zap.Error(err))
			a.failAndReturnPower(report, err.Error())
			a.ack()
			return
		}

		finished, err := a.persistTaskResult(report.ID, checkpoint, task, raw, promptTokens, completionTokens, totalTokens)
		if err != nil {
			flog.Error("[pg] save ai diagnose optimize report task failed", zap.Uint("report_id", report.ID), zap.Error(err))
			a.releaseTaskLease(report.ID)
			a.nack()
			return
		}
		if !finished {
			continue
		}
		if err = a.completeReport(report.ID); err != nil {
			flog.Error("[mq] complete ai diagnose optimize report failed", zap.Uint("report_id", report.ID), zap.Error(err))
			var latest models.AIDiagnoseOptimizeReport
			if tx, queryErr := fit.HandleGormQueryErrorFromTx(fit.PG.Take(&latest, report.ID)); queryErr == nil && tx.RowsAffected > 0 {
				a.failAndReturnPower(latest, err.Error())
			}
		}
		a.ack()
		return
	}
}

func (a *AIDiagnoseOptimizeReportLogic) claimNextTask() (models.AIDiagnoseOptimizeReport, rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint, *rabbitmqtypes.AIDiagnoseOptimizeReportTask, bool, error) {
	var report models.AIDiagnoseOptimizeReport
	var checkpoint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint
	var task *rabbitmqtypes.AIDiagnoseOptimizeReportTask
	acquired := false
	err := fit.PG.Transaction(func(tx *gorm.DB) error {
		reportTx, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&report, a.reportID))
		if err != nil {
			return err
		}
		if reportTx.RowsAffected == 0 || report.Status == bizstatus.AIDiagnoseOptimizeReportStatusCompleted || report.Status == bizstatus.AIDiagnoseOptimizeReportStatusFailed {
			return nil
		}
		if report.Status != bizstatus.AIDiagnoseOptimizeReportStatusPending && report.Status != bizstatus.AIDiagnoseOptimizeReportStatusGenerating {
			return nil
		}

		publicExtensions, currentCheckpoint, exists, err := parseAIDiagnoseOptimizeReportExtensions(report.Extensions)
		if err != nil {
			return err
		}
		if exists && currentCheckpoint.NextTaskIndex < len(currentCheckpoint.Blueprint.Tasks) && currentCheckpoint.RunningTaskID != "" && currentCheckpoint.LeaseExpiresAt.After(time.Now()) {
			return nil
		}
		if !exists {
			currentCheckpoint = rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint{RunningTaskID: "blueprint", LeaseExpiresAt: time.Now().Add(aiDiagnoseOptimizeReportLease)}
		} else if currentCheckpoint.NextTaskIndex < len(currentCheckpoint.Blueprint.Tasks) {
			next := currentCheckpoint.Blueprint.Tasks[currentCheckpoint.NextTaskIndex]
			currentCheckpoint.RunningTaskID = next.ID
			currentCheckpoint.LeaseExpiresAt = time.Now().Add(aiDiagnoseOptimizeReportLease)
			item := next
			task = &item
		}
		if report.Status == bizstatus.AIDiagnoseOptimizeReportStatusPending {
			report.Status = bizstatus.AIDiagnoseOptimizeReportStatusGenerating
			report.StartedAt = ptrTime(time.Now())
			report.RetryCount++
		}
		extensions, err := marshalAIDiagnoseOptimizeReportExtensions(publicExtensions, currentCheckpoint)
		if err != nil {
			return err
		}
		if err = tx.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{
			"status":      report.Status,
			"started_at":  report.StartedAt,
			"retry_count": report.RetryCount,
			"extensions":  extensions,
		}).Error; err != nil {
			return err
		}
		checkpoint = currentCheckpoint
		acquired = true
		return nil
	})
	return report, checkpoint, task, acquired, err
}

func (a *AIDiagnoseOptimizeReportLogic) generateBlueprint(report models.AIDiagnoseOptimizeReport) (rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint, int, int, int, error) {
	var checkpoint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint
	diagnosisSource, err := a.getDiagnosisSource(report)
	if err != nil {
		return checkpoint, 0, 0, 0, err
	}
	promptText, err := a.getPromptText()
	if err != nil {
		return checkpoint, 0, 0, 0, err
	}
	var blueprint rabbitmqtypes.AIDiagnoseOptimizeReportBlueprint
	var lastErr error
	promptTokens, completionTokens, totalTokens := 0, 0, 0
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		message, genErr := a.generateMessage(promptText, aiDiagnoseOptimizeReportBlueprintSchema+"\n以下是当前诊断报告，请先制定简短的生成总纲：\n{diagnosis_report}", map[string]any{"diagnosis_report": diagnosisSource})
		if genErr != nil {
			return checkpoint, promptTokens, completionTokens, totalTokens, genErr
		}
		attemptPrompt, attemptCompletion, attemptTotal := responseUsage(message)
		promptTokens += attemptPrompt
		completionTokens += attemptCompletion
		totalTokens += attemptTotal
		raw := extractJSONObject(message.Content)
		if unmarshalErr := json.Unmarshal([]byte(raw), &blueprint); unmarshalErr != nil {
			lastErr = aiDiagnoseOptimizeReportTerminalError{err: fmt.Errorf("解析优化报告任务总纲失败: %w", unmarshalErr)}
		} else if validateErr := blueprint.Validate(); validateErr != nil {
			lastErr = aiDiagnoseOptimizeReportTerminalError{err: validateErr}
		} else {
			lastErr = nil
			break
		}
		flog.Warn("[mq] ai diagnose optimize report blueprint invalid, retrying", zap.Uint("report_id", report.ID), zap.Int("attempt", attempt+1), zap.Error(lastErr))
	}
	if lastErr != nil {
		return checkpoint, promptTokens, completionTokens, totalTokens, lastErr
	}
	checkpoint.Blueprint = blueprint
	return checkpoint, promptTokens, completionTokens, totalTokens, nil
}

func (a *AIDiagnoseOptimizeReportLogic) generateTask(report models.AIDiagnoseOptimizeReport, checkpoint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint, task rabbitmqtypes.AIDiagnoseOptimizeReportTask) (string, int, int, int, error) {
	diagnosisSource, err := a.getDiagnosisSource(report)
	if err != nil {
		return "", 0, 0, 0, err
	}
	promptText, err := a.getPromptText()
	if err != nil {
		return "", 0, 0, 0, err
	}
	blueprint, _ := json.Marshal(checkpoint.Blueprint)
	taskJSON, _ := json.Marshal(task)
	userPrompt := fmt.Sprintf("%s\n以下是不可修改的策略总纲：\n{blueprint}\n当前只执行这一个任务：\n{task}\n诊断报告：\n{diagnosis_report}", aiDiagnoseOptimizeReportTaskSchema(task.Type))

	var raw string
	var lastErr error
	promptTokens, completionTokens, totalTokens := 0, 0, 0
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		message, genErr := a.generateMessage(promptText, userPrompt, map[string]any{
			"blueprint":        string(blueprint),
			"task":             string(taskJSON),
			"diagnosis_report": diagnosisSource,
		})
		if genErr != nil {
			return "", promptTokens, completionTokens, totalTokens, genErr
		}
		attemptPrompt, attemptCompletion, attemptTotal := responseUsage(message)
		promptTokens += attemptPrompt
		completionTokens += attemptCompletion
		totalTokens += attemptTotal
		candidate := extractJSONObject(message.Content)
		candidate, err = normalizeAIDiagnoseOptimizeReportTaskOutput(task.Type, candidate)
		if err == nil {
			err = a.validateTaskOutput(task, candidate)
		}
		if err != nil {
			lastErr = aiDiagnoseOptimizeReportTerminalError{err: err}
			flog.Warn("[mq] ai diagnose optimize report task output invalid, retrying", zap.Uint("report_id", report.ID), zap.String("task_id", task.ID), zap.Int("attempt", attempt+1), zap.Error(err))
			continue
		}
		raw = candidate
		lastErr = nil
		break
	}
	if lastErr != nil {
		return "", promptTokens, completionTokens, totalTokens, lastErr
	}
	return raw, promptTokens, completionTokens, totalTokens, nil
}

func (a *AIDiagnoseOptimizeReportLogic) persistTaskResult(reportID uint, blueprint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint, task *rabbitmqtypes.AIDiagnoseOptimizeReportTask, raw string, promptTokens, completionTokens, totalTokens int) (bool, error) {
	finished := false
	err := fit.PG.Transaction(func(tx *gorm.DB) error {
		var report models.AIDiagnoseOptimizeReport
		reportTx, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&report, reportID))
		if err != nil {
			return err
		}
		if reportTx.RowsAffected == 0 || report.Status != bizstatus.AIDiagnoseOptimizeReportStatusGenerating {
			return nil
		}
		publicExtensions, checkpoint, exists, err := parseAIDiagnoseOptimizeReportExtensions(report.Extensions)
		if err != nil || !exists {
			return fmt.Errorf("优化报告生成检查点不存在")
		}
		generationProgress := report.GenerationProgress
		if task == nil {
			if checkpoint.RunningTaskID != "blueprint" {
				return nil
			}
			checkpoint.Blueprint = blueprint.Blueprint
			generationProgress = 0
		} else {
			if checkpoint.RunningTaskID != task.ID || checkpoint.NextTaskIndex >= len(checkpoint.Blueprint.Tasks) || checkpoint.Blueprint.Tasks[checkpoint.NextTaskIndex].ID != task.ID {
				return nil
			}
			if err = mergeAIDiagnoseOptimizeReportTask(&report, *task, raw); err != nil {
				return err
			}
			checkpoint.CompletedTaskIDs = append(checkpoint.CompletedTaskIDs, task.ID)
			checkpoint.NextTaskIndex++
			generationProgress = uint8(len(checkpoint.CompletedTaskIDs) * 100 / len(checkpoint.Blueprint.Tasks))
		}
		checkpoint.RunningTaskID = ""
		checkpoint.LeaseExpiresAt = time.Time{}
		extensions, err := marshalAIDiagnoseOptimizeReportExtensions(publicExtensions, checkpoint)
		if err != nil {
			return err
		}
		updates := map[string]any{
			"summary":                report.Summary,
			"citation_gaps":          report.CitationGaps,
			"content_assets":         report.ContentAssets,
			"authority_plan":         report.AuthorityPlan,
			"execution_plan":         report.ExecutionPlan,
			"extensions":             extensions,
			"generation_progress":    generationProgress,
			"prompt_token_count":     report.PromptTokenCount + promptTokens,
			"completion_token_count": report.CompletionTokenCount + completionTokens,
			"total_token_count":      report.TotalTokenCount + totalTokens,
		}
		if err = tx.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(updates).Error; err != nil {
			return err
		}
		finished = task != nil && checkpoint.NextTaskIndex >= len(checkpoint.Blueprint.Tasks)
		return nil
	})
	return finished, err
}

func parseAIDiagnoseOptimizeReportExtensions(value string) (map[string]any, rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint, bool, error) {
	publicExtensions := make(map[string]any)
	var checkpoint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint
	if strings.TrimSpace(value) == "" {
		return publicExtensions, checkpoint, false, nil
	}
	if err := json.Unmarshal([]byte(value), &publicExtensions); err != nil {
		return nil, checkpoint, false, err
	}
	generation, ok := publicExtensions["_generation"]
	if !ok {
		return publicExtensions, checkpoint, false, nil
	}
	data, err := json.Marshal(generation)
	if err != nil {
		return nil, checkpoint, false, err
	}
	if err = json.Unmarshal(data, &checkpoint); err != nil {
		return nil, checkpoint, false, err
	}
	delete(publicExtensions, "_generation")
	return publicExtensions, checkpoint, true, nil
}

func marshalAIDiagnoseOptimizeReportExtensions(publicExtensions map[string]any, checkpoint rabbitmqtypes.AIDiagnoseOptimizeReportCheckpoint) (string, error) {
	if publicExtensions == nil {
		publicExtensions = make(map[string]any)
	}
	publicExtensions["_generation"] = checkpoint
	data, err := json.Marshal(publicExtensions)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func mergeAIDiagnoseOptimizeReportTask(report *models.AIDiagnoseOptimizeReport, task rabbitmqtypes.AIDiagnoseOptimizeReportTask, raw string) error {
	switch task.Type {
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskSummary:
		report.Summary = raw
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskCitationGap:
		var items []rabbitmqtypes.AIDiagnoseOptimizeCitationGap
		var item rabbitmqtypes.AIDiagnoseOptimizeCitationGap
		if err := json.Unmarshal([]byte(report.CitationGaps), &items); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return err
		}
		items = append(items, item)
		data, _ := json.Marshal(items)
		report.CitationGaps = string(data)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskContentAsset:
		var items []rabbitmqtypes.AIDiagnoseOptimizeContentAsset
		var item rabbitmqtypes.AIDiagnoseOptimizeContentAsset
		if err := json.Unmarshal([]byte(report.ContentAssets), &items); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return err
		}
		items = append(items, item)
		data, _ := json.Marshal(items)
		report.ContentAssets = string(data)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskAuthorityPlan:
		var items []rabbitmqtypes.AIDiagnoseOptimizeAuthorityPlan
		var item rabbitmqtypes.AIDiagnoseOptimizeAuthorityPlan
		if err := json.Unmarshal([]byte(report.AuthorityPlan), &items); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return err
		}
		items = append(items, item)
		data, _ := json.Marshal(items)
		report.AuthorityPlan = string(data)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionOverview:
		var result struct {
			OverallGoal string `json:"overall_goal"`
		}
		var plan rabbitmqtypes.AIDiagnoseOptimizeExecutionPlan
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(report.ExecutionPlan), &plan); err != nil {
			return err
		}
		plan.OverallGoal = result.OverallGoal
		data, _ := json.Marshal(plan)
		report.ExecutionPlan = string(data)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionPhase:
		var phase rabbitmqtypes.AIDiagnoseOptimizeExecutionPhase
		var plan rabbitmqtypes.AIDiagnoseOptimizeExecutionPlan
		if err := json.Unmarshal([]byte(raw), &phase); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(report.ExecutionPlan), &plan); err != nil {
			return err
		}
		plan.Phases = append(plan.Phases, phase)
		data, _ := json.Marshal(plan)
		report.ExecutionPlan = string(data)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskReDiagnosisPlan:
		var rediagnosis rabbitmqtypes.AIDiagnoseOptimizeReDiagnosisPlan
		var plan rabbitmqtypes.AIDiagnoseOptimizeExecutionPlan
		if err := json.Unmarshal([]byte(raw), &rediagnosis); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(report.ExecutionPlan), &plan); err != nil {
			return err
		}
		plan.ReDiagnosisPlan = rediagnosis
		data, _ := json.Marshal(plan)
		report.ExecutionPlan = string(data)
	default:
		return fmt.Errorf("未知优化报告生成任务类型")
	}
	return nil
}

func buildAIDiagnoseOptimizeReportContent(report models.AIDiagnoseOptimizeReport) (rabbitmqtypes.AIDiagnoseOptimizeReportContent, string, error) {
	var content rabbitmqtypes.AIDiagnoseOptimizeReportContent
	if err := json.Unmarshal([]byte(report.Summary), &content.Summary); err != nil {
		return content, "", err
	}
	if err := json.Unmarshal([]byte(report.CitationGaps), &content.CitationGaps); err != nil {
		return content, "", err
	}
	if err := json.Unmarshal([]byte(report.ContentAssets), &content.ContentAssets); err != nil {
		return content, "", err
	}
	if err := json.Unmarshal([]byte(report.AuthorityPlan), &content.AuthorityPlan); err != nil {
		return content, "", err
	}
	if err := json.Unmarshal([]byte(report.ExecutionPlan), &content.ExecutionPlan); err != nil {
		return content, "", err
	}
	publicExtensions, _, _, err := parseAIDiagnoseOptimizeReportExtensions(report.Extensions)
	if err != nil {
		return content, "", err
	}
	content.Extensions = publicExtensions
	data, err := json.Marshal(publicExtensions)
	if err != nil {
		return content, "", err
	}
	return content, string(data), nil
}

func requireAIDiagnoseOptimizeReportFields(values ...string) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("必填字段不能为空")
		}
	}
	return nil
}

func (a *AIDiagnoseOptimizeReportLogic) completeReport(reportID uint) error {
	var report models.AIDiagnoseOptimizeReport
	tx, err := fit.HandleGormQueryErrorFromTx(fit.PG.Take(&report, reportID))
	if err != nil {
		return err
	}
	if tx.RowsAffected == 0 || report.Status != bizstatus.AIDiagnoseOptimizeReportStatusGenerating {
		return nil
	}
	content, extensions, err := buildAIDiagnoseOptimizeReportContent(report)
	if err != nil {
		return err
	}
	if err = content.Validate(); err != nil {
		return err
	}
	if err = fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ? AND status = ?", report.ID, bizstatus.AIDiagnoseOptimizeReportStatusGenerating).Update("extensions", extensions).Error; err != nil {
		return err
	}
	if report.Power == 0 {
		return fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ? AND status = ?", report.ID, bizstatus.AIDiagnoseOptimizeReportStatusGenerating).Updates(map[string]any{"status": bizstatus.AIDiagnoseOptimizeReportStatusCompleted, "generated_at": time.Now(), "generation_progress": 100}).Error
	}
	if err = fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ? AND power_status = ?", report.ID, bizstatus.AIDiagnoseOptimizeReportPowerStatusFrozen).Update("power_status", bizstatus.AIDiagnoseOptimizeReportPowerStatusDeducting).Error; err != nil {
		return err
	}
	if err = a.deductPower(report); err != nil {
		a.markPowerException(report.ID, err.Error())
		return nil
	}
	return fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{"status": bizstatus.AIDiagnoseOptimizeReportStatusCompleted, "generated_at": time.Now(), "generation_progress": 100, "power_status": bizstatus.AIDiagnoseOptimizeReportPowerStatusDeducted, "power_deducted_at": time.Now(), "power_error_message": ""}).Error
}

func (a *AIDiagnoseOptimizeReportLogic) getDiagnosisSource(report models.AIDiagnoseOptimizeReport) (string, error) {
	var row models.DiagnosisReportRow
	err := fit.PG.Model(&models.DiagnosisReportRow{}).
		Select("document - 'ai_raw_responses' - 'ai_analysis' AS document").
		Where("task_id = ?", report.DiagnoseTaskID).Order("created_at DESC, report_id DESC").Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", aiDiagnoseOptimizeReportTerminalError{err: fmt.Errorf("诊断报告不存在")}
	}
	if err != nil {
		return "", err
	}
	var diagnosis models.DiagnosisReportDocument
	if err = json.Unmarshal(row.Document, &diagnosis); err != nil {
		return "", aiDiagnoseOptimizeReportTerminalError{err: fmt.Errorf("解析诊断报告失败")}
	}
	if diagnosis.Status != "completed" {
		return "", aiDiagnoseOptimizeReportTerminalError{err: fmt.Errorf("诊断报告未完成")}
	}
	return string(row.Document), nil
}

func (a *AIDiagnoseOptimizeReportLogic) getPromptText() (string, error) {
	pkey := fmt.Sprintf("%s:REMOTE_CONFIG:PROMPTS", rediskeys.Namespace)
	promptText, err := fit.RDB.HGet(context.Background(), pkey, aiDiagnoseOptimizeReportPromptKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return "", err
	}
	if strings.TrimSpace(promptText) == "" {
		return "", aiDiagnoseOptimizeReportTerminalError{err: fmt.Errorf("优化报告提示词模板未配置")}
	}
	return promptText, nil
}

func (a *AIDiagnoseOptimizeReportLogic) generateMessage(systemPrompt, userPrompt string, variables map[string]any) (*schema.Message, error) {
	var response *schema.Message
	err := retry.Do(func() error {
		template := prompt.FromMessages(schema.FString, schema.SystemMessage(systemPrompt), schema.UserMessage(userPrompt))
		messages, err := template.Format(context.Background(), variables)
		if err != nil {
			return err
		}
		ml, err := model.GetMasterModel()
		if err != nil {
			return err
		}
		response, err = ml.Generate(context.Background(), messages)
		return err
	}, retry.Attempts(3), retry.Delay(time.Second))
	return response, err
}

func normalizeAIDiagnoseOptimizeReportTaskOutput(taskType, raw string) (string, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		return "", fmt.Errorf("解析优化报告任务结果失败: %w", err)
	}
	if wrapped, ok := envelope[taskType]; ok {
		raw = string(wrapped)
	}
	if taskType == rabbitmqtypes.AIDiagnoseOptimizeReportTaskAuthorityPlan {
		return normalizeAIDiagnoseOptimizeAuthorityPlanAction(raw)
	}
	if taskType != rabbitmqtypes.AIDiagnoseOptimizeReportTaskContentAsset {
		return raw, nil
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result == nil {
		return "", fmt.Errorf("优化报告任务结果%s必须是对象", taskType)
	}
	acceptanceCriteria, ok := result["acceptance_criteria"]
	if !ok {
		return raw, nil
	}
	criteria, ok := acceptanceCriteria.([]any)
	if !ok {
		if _, ok = acceptanceCriteria.(string); !ok {
			return "", fmt.Errorf("内容资产验收标准必须是字符串或字符串数组")
		}
		return raw, nil
	}
	values := make([]string, 0, len(criteria))
	for _, value := range criteria {
		item, ok := value.(string)
		if !ok {
			return "", fmt.Errorf("内容资产验收标准数组只能包含字符串")
		}
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	result["acceptance_criteria"] = strings.Join(values, "；")
	data, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func normalizeAIDiagnoseOptimizeAuthorityPlanAction(raw string) (string, error) {
	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result == nil {
		return "", fmt.Errorf("权威建设计划必须是对象")
	}
	action, ok := result["action"]
	if !ok {
		return raw, nil
	}
	if _, ok = action.(string); ok {
		return raw, nil
	}
	value, ok := action.(map[string]any)
	if !ok {
		return "", fmt.Errorf("权威建设行动必须是字符串或对象")
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	result["action"] = string(data)
	data, err = json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *AIDiagnoseOptimizeReportLogic) validateTaskOutput(task rabbitmqtypes.AIDiagnoseOptimizeReportTask, raw string) error {
	switch task.Type {
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskSummary:
		var result rabbitmqtypes.AIDiagnoseOptimizeSummary
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析优化报告概览失败: %w", err)
		}
		return result.Validate()
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskCitationGap:
		var result rabbitmqtypes.AIDiagnoseOptimizeCitationGap
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析引用缺口失败: %w", err)
		}
		return result.Validate()
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskContentAsset:
		var result rabbitmqtypes.AIDiagnoseOptimizeContentAsset
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析内容资产建议失败: %w", err)
		}
		return result.Validate()
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskAuthorityPlan:
		var result rabbitmqtypes.AIDiagnoseOptimizeAuthorityPlan
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析权威建设计划失败: %w", err)
		}
		return result.Validate()
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionOverview:
		var result struct {
			OverallGoal string `json:"overall_goal"`
		}
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析执行计划总目标失败: %w", err)
		}
		return requireAIDiagnoseOptimizeReportFields(result.OverallGoal)
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionPhase:
		var result rabbitmqtypes.AIDiagnoseOptimizeExecutionPhase
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析执行计划阶段失败: %w", err)
		}
		return (rabbitmqtypes.AIDiagnoseOptimizeExecutionPlan{OverallGoal: "pending", Phases: []rabbitmqtypes.AIDiagnoseOptimizeExecutionPhase{result}, ReDiagnosisPlan: rabbitmqtypes.AIDiagnoseOptimizeReDiagnosisPlan{RecommendedAfter: "pending", Focus: "pending"}}).Validate()
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskReDiagnosisPlan:
		var result rabbitmqtypes.AIDiagnoseOptimizeReDiagnosisPlan
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fmt.Errorf("解析复诊计划失败: %w", err)
		}
		return requireAIDiagnoseOptimizeReportFields(result.RecommendedAfter, result.Focus)
	default:
		return fmt.Errorf("未知优化报告生成任务类型")
	}
}

func (a *AIDiagnoseOptimizeReportLogic) releaseTaskLease(reportID uint) {
	if err := fit.PG.Transaction(func(tx *gorm.DB) error {
		var report models.AIDiagnoseOptimizeReport
		reportTx, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&report, reportID))
		if err != nil || reportTx.RowsAffected == 0 || report.Status != bizstatus.AIDiagnoseOptimizeReportStatusGenerating {
			return err
		}
		publicExtensions, checkpoint, exists, err := parseAIDiagnoseOptimizeReportExtensions(report.Extensions)
		if err != nil || !exists {
			return err
		}
		checkpoint.RunningTaskID = ""
		checkpoint.LeaseExpiresAt = time.Time{}
		extensions, err := marshalAIDiagnoseOptimizeReportExtensions(publicExtensions, checkpoint)
		if err != nil {
			return err
		}
		return tx.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Update("extensions", extensions).Error
	}); err != nil {
		flog.Error("[pg] release ai diagnose optimize report task lease failed", zap.Uint("report_id", reportID), zap.Error(err))
	}
}

func diagnoseOptimizeReportPayer(report models.AIDiagnoseOptimizeReport) (diagnosistask.Payer, error) {
	var task models.AIDiagnoseTask
	if err := fit.HandleGormQueryError(fit.PG.Select("id,user_id,tenant_id,user_platform_id").Model(&models.AIDiagnoseTask{}).First(&task, report.DiagnoseTaskID).Error); err != nil {
		return diagnosistask.Payer{}, err
	}
	return diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}, nil
}

func (a *AIDiagnoseOptimizeReportLogic) deductPower(report models.AIDiagnoseOptimizeReport) error {
	payer, err := diagnoseOptimizeReportPayer(report)
	if err != nil {
		return err
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	defer conn.Close()
	return payer.DeductFrozen(context.Background(), conn, report.Power, "AI诊断优化报告消耗", aiDiagnoseOptimizeReportBizType, strconv.Itoa(int(report.ID)))
}

func (a *AIDiagnoseOptimizeReportLogic) failAndReturnPower(report models.AIDiagnoseOptimizeReport, reason string) {
	now := time.Now()
	if report.Power == 0 {
		if err := fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{"status": bizstatus.AIDiagnoseOptimizeReportStatusFailed, "failed_at": now, "failure_reason": truncateAIDiagnoseOptimizeReportError(reason)}).Error; err != nil {
			flog.Error("[pg] update free ai diagnose optimize report failure failed", zap.Uint("report_id", report.ID), zap.Error(err))
		}
		return
	}
	if err := fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{"status": bizstatus.AIDiagnoseOptimizeReportStatusFailed, "failed_at": now, "failure_reason": truncateAIDiagnoseOptimizeReportError(reason), "power_status": bizstatus.AIDiagnoseOptimizeReportPowerStatusReturning}).Error; err != nil {
		flog.Error("[pg] update ai diagnose optimize report return state failed", zap.Uint("report_id", report.ID), zap.Error(err))
		return
	}
	payer, payerErr := diagnoseOptimizeReportPayer(report)
	if payerErr != nil {
		a.markPowerException(report.ID, payerErr.Error())
		return
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		a.markPowerException(report.ID, err.Error())
		return
	}
	defer conn.Close()
	if err := payer.ReturnPreDeduct(context.Background(), conn, report.Power, "AI诊断优化报告生成失败退回", aiDiagnoseOptimizeReportBizType, strconv.Itoa(int(report.ID))); err != nil {
		a.markPowerException(report.ID, err.Error())
		return
	}
	if err := fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{"power_status": bizstatus.AIDiagnoseOptimizeReportPowerStatusReturned, "power_returned_at": now}).Error; err != nil {
		flog.Error("[pg] complete ai diagnose optimize report power return failed", zap.Uint("report_id", report.ID), zap.Error(err))
	}
}

func (a *AIDiagnoseOptimizeReportLogic) markPowerException(reportID uint, message string) {
	if err := fit.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", reportID).Updates(map[string]any{"power_status": bizstatus.AIDiagnoseOptimizeReportPowerStatusException, "power_error_message": truncateAIDiagnoseOptimizeReportError(message)}).Error; err != nil {
		flog.Error("[pg] mark ai diagnose optimize report power exception failed", zap.Uint("report_id", reportID), zap.Error(err))
	}
}

func (a *AIDiagnoseOptimizeReportLogic) ack() {
	if err := a.msg.Ack(false); err != nil {
		flog.Error("[mq] ai diagnose optimize report ack failed", zap.Error(err))
	}
}
func (a *AIDiagnoseOptimizeReportLogic) nack() {
	if err := a.msg.Nack(false, true); err != nil {
		flog.Error("[mq] ai diagnose optimize report nack failed", zap.Error(err))
	}
}

func responseUsage(message *schema.Message) (int, int, int) {
	if message != nil && message.ResponseMeta != nil && message.ResponseMeta.Usage != nil {
		return message.ResponseMeta.Usage.PromptTokens, message.ResponseMeta.Usage.CompletionTokens, message.ResponseMeta.Usage.TotalTokens
	}
	return 0, 0, 0
}

func ptrTime(value time.Time) *time.Time { return &value }

func truncateAIDiagnoseOptimizeReportError(message string) string {
	runes := []rune(message)
	if len(runes) <= 1000 {
		return message
	}
	return string(runes[:1000])
}

const aiDiagnoseOptimizeReportBlueprintSchema = `只输出一个JSON对象，不要Markdown。生成一个短小的策略总纲和任务分解，根字段只能是strategy_context、tasks。strategy_context必须有brand_positioning、priority_scenarios数组、core_gaps数组(id、priority、statement)、ninety_day_goal、constraints数组。tasks按执行顺序列出，每项必须有id、type、gap_ids、focus、expected_cycle。type只能是summary、citation_gap、content_asset、authority_plan、execution_overview、execution_phase、rediagnosis_plan。必须恰好一个summary、一个execution_overview、一个rediagnosis_plan，至少一个citation_gap、content_asset、authority_plan、execution_phase。每个任务只生成一个小单元，禁止让任何任务输出完整报告。所有方向只基于诊断事实。`

func aiDiagnoseOptimizeReportTaskSchema(taskType string) string {
	switch taskType {
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskSummary:
		return `只输出一个JSON对象，不要Markdown。输出优化报告summary，必须有citation_readiness_score(0-100)、current_assessment、primary_blocker、top_opportunity、core_strategy、expected_outcome。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskCitationGap:
		return `只输出一个JSON对象，不要Markdown。输出一条citation_gap，必须有priority(P0/P1/P2)、gap_type、diagnosis_evidence、why_it_blocks_citation、recommended_action、expected_signal、estimated_cycle。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskContentAsset:
		return `只输出一个JSON对象，不要Markdown。输出一条content_asset，必须有priority(P0/P1/P2)、asset_type、title、diagnosis_evidence、target_questions数组、content_outline数组、citation_elements数组、why_it_helps、acceptance_criteria字符串、estimated_cycle。acceptance_criteria必须是单个字符串，禁止输出数组。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskAuthorityPlan:
		return `只输出一个JSON对象，不要Markdown。输出一条authority_plan，必须有priority(P0/P1/P2)、channel_type、target_direction、diagnosis_evidence、action字符串、evidence_to_build数组、why_it_helps、estimated_cycle、success_metric。action必须是单个字符串，禁止输出对象或数组。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionOverview:
		return `只输出一个JSON对象，不要Markdown。输出执行计划总目标，必须且只能有overall_goal。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskExecutionPhase:
		return `只输出一个JSON对象，不要Markdown。输出一个执行阶段，必须有period、goal、actions数组；每个action必须有priority(P0/P1/P2)、diagnosis_evidence、action、why_it_helps、owner_type、success_metric、estimated_cycle，所有字段必须完整填写，禁止省略、留空或null。只扩展当前任务。`
	case rabbitmqtypes.AIDiagnoseOptimizeReportTaskReDiagnosisPlan:
		return `只输出一个JSON对象，不要Markdown。输出复诊计划，必须有recommended_after、focus。只扩展当前任务。`
	default:
		return ""
	}
}
