package specialdiagnosis

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	special "sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/models"
)

type specialWordResponse struct {
	models.SpecialDiagnosisWord
	*models.SpecialDiagnosisTokenUsage
	Progress *special.ReportProgress `json:"report_progress,omitempty"`
}

func (l *Logic) reportWordResponse(word models.SpecialDiagnosisWord, includeUsage bool) specialWordResponse {
	response := specialWordResponse{SpecialDiagnosisWord: word, Progress: special.ReadReportProgress(l.Ctx, word)}
	if includeUsage {
		response.SpecialDiagnosisTokenUsage = &word.SpecialDiagnosisTokenUsage
	}
	return response
}

func (l *Logic) readableTask(id uint64) (models.SpecialDiagnosisTask, bool, error) {
	var task models.SpecialDiagnosisTask
	tenantScope := l.canViewTenantReports()
	query := l.PG.Where("id = ? AND tenant_id = ?", id, l.TenantID)
	if !tenantScope {
		query = query.Where("user_id = ?", l.UserID)
	}
	err := query.Take(&task).Error
	return task, tenantScope, err
}

func reportReadError(err error) (any, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return diagnosticError("专项诊断任务不存在", nil)
	}
	return diagnosticError("查询专项诊断失败", err)
}

func (l *Logic) Detail(taskID uint64, includeMetrics, includePlatforms bool) (any, error) {
	db := l.PG
	task, includeUsage, err := l.readableTask(taskID)
	if err != nil {
		return reportReadError(err)
	}
	words := make([]models.SpecialDiagnosisWord, 0)
	query := db.Omit("ModelUsageEvents").Where("task_id = ?", task.ID).Order("id")
	if !includeMetrics {
		query = query.Omit("Report")
	}
	if err := query.Find(&words).Error; err != nil {
		return diagnosticError("查询关键词进度失败", err)
	}

	captures := make(map[uint][]wordPlatformSummary)
	if includeMetrics && len(words) > 0 {
		var rows []wordPlatformSummary
		err := db.Model(&models.SpecialDiagnosisCapture{}).
			Select("word_id, platform, status, capture_failure_reason, analysis IS NOT NULL AS analyzed, COALESCE(analysis_lease_until > now(), false) AS analyzing, analysis_attempts").
			Where("word_id IN (?)", db.Model(&models.SpecialDiagnosisWord{}).Select("id").Where("task_id = ?", task.ID)).
			Order("id").Scan(&rows).Error
		if err != nil {
			return diagnosticError("查询关键词采集进度失败", err)
		}
		for _, row := range rows {
			captures[row.WordID] = append(captures[row.WordID], row)
		}
	}

	response := make([]wordSummary, 0, len(words))
	for _, word := range words {
		item := wordSummary{specialWordResponse: l.reportWordResponse(word, includeUsage)}
		if includeMetrics {
			item.addMetrics(word.Report, captures[word.ID])
			if item.Progress == nil {
				item.Progress = platformBatchProgress(word, captures[word.ID])
			}
		}
		response = append(response, item)
	}
	taskResponse := struct {
		models.SpecialDiagnosisTask
		EstimatedCompletion *special.CompletionEstimate `json:"estimated_completion,omitempty"`
	}{SpecialDiagnosisTask: task}
	if includeMetrics && task.FundingStatus == "active" {
		if estimate, ok := special.EstimateCompletion(l.Ctx, db, []uint{task.ID})[task.ID]; ok {
			taskResponse.EstimatedCompletion = &estimate
		}
	}
	result := map[string]any{"task": taskResponse, "words": response, "can_view_token_usage": includeUsage}
	if includePlatforms {
		platforms, err := special.TaskPlatforms(db, task.ID)
		if err != nil {
			return diagnosticError("查询任务平台失败", err)
		}
		result["platforms"] = platforms
	}
	return success(result)
}

func (l *Logic) Word(taskID, id uint64) (any, error) {
	db := l.PG
	task, includeUsage, err := l.readableTask(taskID)
	if err != nil {
		return reportReadError(err)
	}

	var word models.SpecialDiagnosisWord
	if err := db.Omit("ModelUsageEvents").Where("id = ? AND task_id = ?", id, task.ID).Take(&word).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return diagnosticError("专项诊断关键词不存在", nil)
		}
		return diagnosticError("查询专项诊断关键词失败", err)
	}

	answers := make([]models.SpecialDiagnosisCapture, 0)
	if err := db.Where("word_id = ?", word.ID).Order("id").Find(&answers).Error; err != nil {
		return diagnosticError("查询采集明细失败", err)
	}
	type answerResponse struct {
		models.SpecialDiagnosisCapture
		Answer json.RawMessage `json:"answer,omitempty"`
	}
	rows := make([]answerResponse, 0, len(answers))
	progressCaptures := make([]wordPlatformSummary, 0, len(answers))
	now := time.Now()
	for _, answer := range answers {
		row := answerResponse{SpecialDiagnosisCapture: answer}
		if answer.Answer != "" {
			if err := json.Unmarshal([]byte(answer.Answer), &row.Answer); err != nil {
				return diagnosticError("解析平台原始回答失败", err)
			}
		}
		rows = append(rows, row)
		progressCaptures = append(progressCaptures, wordPlatformSummary{
			Platform: answer.Platform, Status: answer.Status, Analyzed: answer.Analysis != "",
			Analyzing:        answer.AnalysisLeaseUntil != nil && answer.AnalysisLeaseUntil.After(now),
			AnalysisAttempts: answer.AnalysisAttempts,
		})
	}
	var report *models.SpecialDiagnosisReport
	var legacyReport string
	if word.Report != "" {
		var structured models.SpecialDiagnosisReport
		if err := json.Unmarshal([]byte(word.Report), &structured); err == nil && (structured.Version >= 1 && structured.Version <= 3) {
			report = &structured
		} else {
			legacyReport = word.Report
		}
	}
	var charged, refunded, frozen int
	for _, capture := range answers {
		switch capture.PowerStatus {
		case 1:
			frozen++
		case 2:
			charged++
		case 3:
			refunded++
		}
	}
	wordResponse := l.reportWordResponse(word, includeUsage)
	if wordResponse.Progress == nil {
		wordResponse.Progress = platformBatchProgress(word, progressCaptures)
	}
	return success(map[string]any{
		"word": wordResponse, "answers": rows, "report": report, "legacy_report": legacyReport,
		"billing": map[string]any{
			"unit_price": task.UnitPrice, "funding_status": task.FundingStatus, "charged": float64(charged) * task.UnitPrice,
			"refunded": float64(refunded) * task.UnitPrice, "pending": float64(frozen) * task.UnitPrice,
		},
	})
}
