package specialdiagnosis

import (
	"encoding/json"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"time"

	"sourcebuild.cn/code/microservices/geo/models"
)

const tokenUsagePageSize = 30

type tokenUsageEntry struct {
	ID           string    `json:"id"`
	Stage        string    `json:"stage"`
	Provider     string    `json:"provider,omitempty"`
	Model        string    `json:"model,omitempty"`
	Platform     string    `json:"platform,omitempty"`
	WordIDsJSON  string    `json:"-"`
	Keywords     []string  `json:"keywords,omitempty" gorm:"-"`
	Retry        bool      `json:"retry"`
	StartedAt    time.Time `json:"started_at"`
	DurationMS   int64     `json:"duration_ms"`
	Outcome      string    `json:"outcome"`
	ErrorReason  string    `json:"error_reason,omitempty"`
	FinishReason string    `json:"finish_reason,omitempty"`
	InputTokens  *int64    `json:"input_tokens"`
	OutputTokens *int64    `json:"output_tokens"`
	TotalTokens  *int64    `json:"total_tokens"`
}

func (l *Logic) TokenUsage(taskID, wordID uint64, page int) (any, error) {
	task, canViewUsage, err := l.readableTask(taskID)
	if err != nil {
		return reportReadError(err)
	}
	if !canViewUsage {
		return diagnosticError("无权查看专项诊断 Token 明细", nil)
	}

	db := l.PG.WithContext(l.Ctx)
	rows := make([]tokenUsageEntry, 0, tokenUsagePageSize+1)
	err = db.Raw(`SELECT e.id, e.stage, e.provider, e.model, e.platform, e.word_ids::text AS word_ids_json,
			e.retry, e.started_at, e.duration_ms, e.outcome, e.error_reason, e.finish_reason, e.input_tokens, e.output_tokens, e.total_tokens
		FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w
		CROSS JOIN LATERAL jsonb_to_recordset(w.model_usage_events) AS e(
			id text, stage text, provider text, model text, platform text, word_ids jsonb, retry boolean,
			started_at timestamptz, duration_ms bigint, outcome text, error_reason text, finish_reason text, input_tokens bigint, output_tokens bigint, total_tokens bigint)
		WHERE w.task_id = ? AND w.deleted_at IS NULL
			AND (? = 0 OR e.word_ids @> jsonb_build_array(CAST(? AS bigint)))
		ORDER BY e.started_at DESC NULLS LAST, e.id DESC
		LIMIT ? OFFSET ?`, task.ID, wordID, wordID, tokenUsagePageSize+1, (page-1)*tokenUsagePageSize).Scan(&rows).Error
	if err != nil {
		return diagnosticError("查询 Token 调用明细失败", err)
	}

	hasMore := len(rows) > tokenUsagePageSize
	if hasMore {
		rows = rows[:tokenUsagePageSize]
	}
	if len(rows) > 0 {
		var words []models.SpecialDiagnosisWord
		if err := db.Select("id", "keyword").Where("task_id = ?", task.ID).Find(&words).Error; err != nil {
			return diagnosticError("查询调用明细的关键词失败", err)
		}
		keywords := make(map[uint]string, len(words))
		for _, word := range words {
			keywords[word.ID] = word.Keyword
		}
		for i := range rows {
			var ids []uint
			if json.Unmarshal([]byte(rows[i].WordIDsJSON), &ids) != nil {
				continue
			}
			for _, id := range ids {
				if keyword := keywords[id]; keyword != "" {
					rows[i].Keywords = append(rows[i].Keywords, keyword)
				}
			}
		}
	}
	return success(map[string]any{"rows": rows, "has_more": hasMore})
}
