package specialdiagnosis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

const (
	usagePlatformSingle     = "platform_single"
	usagePlatformBatch      = "platform_batch"
	usagePlatformRepair     = "platform_json_repair"
	usagePlatformContinue   = "platform_continuation"
	usagePlatformCore       = "platform_core"
	usagePlatformSupplement = "platform_supplement"
	usageSummary            = "keyword_summary"
	usageSummaryRepair      = "summary_json_repair"
	usageSummaryContinue    = "summary_continuation"
)

type modelUsageCall struct {
	ID           string    `json:"id"`
	Stage        string    `json:"stage"`
	Provider     string    `json:"provider,omitempty"`
	Model        string    `json:"model,omitempty"`
	Platform     string    `json:"platform,omitempty"`
	WordIDs      []uint    `json:"word_ids"`
	Retry        bool      `json:"retry"`
	StartedAt    time.Time `json:"started_at"`
	DurationMS   int64     `json:"duration_ms"`
	Outcome      string    `json:"outcome"`
	FinishReason string    `json:"finish_reason,omitempty"`
	ErrorReason  string    `json:"error_reason,omitempty"`
	InputTokens  *int      `json:"input_tokens"`
	OutputTokens *int      `json:"output_tokens"`
	TotalTokens  *int      `json:"total_tokens"`
}

const truncatedAnalysisReason = "模型输出达到上限"

func (call modelUsageCall) truncated() bool {
	return call.FinishReason == "length" || call.FinishReason == "max_tokens" || call.FinishReason == "model_context_window_exceeded"
}

func (w *Worker) recordModelUsage(ctx context.Context, call modelUsageCall, message *schema.Message, callErr error) (modelUsageCall, error) {
	call.ID = uuidutil.GenerateShort22()
	slices.Sort(call.WordIDs)
	call.DurationMS = time.Since(call.StartedAt).Milliseconds()
	call.Outcome = "ok"
	if message != nil && message.ResponseMeta != nil {
		call.FinishReason = message.ResponseMeta.FinishReason
	}
	switch {
	case errors.Is(callErr, context.DeadlineExceeded):
		call.Outcome = "timeout"
		call.ErrorReason = "模型调用超过等待时限"
	case errors.Is(callErr, context.Canceled):
		call.Outcome = "canceled"
		call.ErrorReason = "模型调用在返回前被取消"
	case callErr != nil:
		call.Outcome = "model_error"
		call.ErrorReason = "模型服务调用失败"
	case call.truncated():
		call.Outcome = "truncated"
		call.ErrorReason = truncatedAnalysisReason
	case message == nil || strings.TrimSpace(message.Content) == "":
		call.Outcome = "empty_response"
		call.ErrorReason = "模型未返回可用内容"
	}
	if message != nil && message.ResponseMeta != nil && message.ResponseMeta.Usage != nil {
		usage := message.ResponseMeta.Usage
		input, output := max(usage.PromptTokens, 0), max(usage.CompletionTokens, 0)
		total := usage.TotalTokens
		if total <= 0 {
			total = input + output
		}
		call.InputTokens, call.OutputTokens, call.TotalTokens = &input, &output, &total
	}
	payload, err := json.Marshal(call)
	if err != nil {
		return call, err
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	split := func(value, index int) int {
		share := value / len(call.WordIDs)
		if index < value%len(call.WordIDs) {
			share++
		}
		return share
	}
	err = w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, wordID := range call.WordIDs {
			updates := make(map[string]any)
			reported := call.TotalTokens != nil && (*call.TotalTokens > 0 || *call.InputTokens > 0 || *call.OutputTokens > 0)
			if reported {
				updates["input_tokens"] = gorm.Expr("input_tokens + ?", split(*call.InputTokens, i))
				updates["output_tokens"] = gorm.Expr("output_tokens + ?", split(*call.OutputTokens, i))
				updates["total_tokens"] = gorm.Expr("total_tokens + ?", split(*call.TotalTokens, i))
			}
			if i == 0 {
				updates["model_calls"] = gorm.Expr("model_calls + 1")
				updates["model_usage_events"] = gorm.Expr("model_usage_events || jsonb_build_array(CAST(? AS jsonb))", string(payload))
				if reported {
					updates["usage_reported_calls"] = gorm.Expr("usage_reported_calls + 1")
				}
			}
			if len(updates) == 0 {
				continue
			}
			result := tx.Model(&models.SpecialDiagnosisWord{}).Where("id = ?", wordID).UpdateColumns(updates)
			if result.Error != nil {
				return fmt.Errorf("记录专项诊断关键词 %d 的模型用量: %w", wordID, result.Error)
			}
			if result.RowsAffected != 1 {
				return fmt.Errorf("记录专项诊断关键词 %d 的模型用量时未找到记录", wordID)
			}
		}
		return nil
	})
	return call, err
}

func (w *Worker) markModelUsageOutcome(ctx context.Context, call modelUsageCall, outcome, reason string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	result := w.DB.WithContext(ctx).Exec(`UPDATE `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w
		SET model_usage_events = (
			SELECT jsonb_set(w.model_usage_events, ARRAY[(item.ordinality - 1)::text],
				item.value || jsonb_build_object('outcome', CAST(? AS text), 'error_reason', CAST(? AS text)), false)
			FROM jsonb_array_elements(w.model_usage_events) WITH ORDINALITY AS item(value, ordinality)
			WHERE item.value->>'id' = ?
		)
		WHERE w.id = ? AND w.deleted_at IS NULL AND w.model_usage_events @> jsonb_build_array(jsonb_build_object('id', CAST(? AS text)))`,
		outcome, reason, call.ID, call.WordIDs[0], call.ID)
	logWorkError(ctx, result.Error)
}
