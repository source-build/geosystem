package specialdiagnosis

import (
	"encoding/json"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"gorm.io/gorm"

	requests "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/specialdiagnosis"
	special "sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/models"
)

func (l *Logic) List(input requests.TaskListRequest) (any, error) {
	db, tenant, user := l.PG, l.TenantID, l.UserID
	search := strings.TrimSpace(input.Search)
	if len([]rune(search)) > 255 {
		return diagnosticError("搜索内容最多 255 个字符", nil)
	}
	status := input.Status
	wordStatusFilters := map[string]string{
		"running": "t.funding_status = 'funding' OR (t.funding_status = 'active' AND (w.total = 0 OR w.finished < w.total))",
		"success": "t.funding_status = 'active' AND w.finished = w.total AND w.failed < w.total",
		"partial": "t.funding_status = 'active' AND w.finished = w.total AND w.failed > 0 AND w.failed < w.total",
		"failed":  "t.funding_status = 'rejected' OR (t.funding_status = 'active' AND w.total > 0 AND w.failed = w.total)",
	}
	wordStatusFilter := wordStatusFilters[status]
	if status != "" && status != "funding" && status != "rejected" && wordStatusFilter == "" {
		return diagnosticError("任务状态参数无效", nil)
	}

	type summary struct {
		models.SpecialDiagnosisTask
		models.SpecialDiagnosisTokenUsage `gorm:"embedded" json:"-"`
		Total                             int        `json:"total"`
		Finished                          int        `json:"finished"`
		Failed                            int        `json:"failed"`
		Collecting                        int        `json:"collecting"`
		Analyzing                         int        `json:"analyzing"`
		KeywordSamplesJSON                string     `json:"-"`
		BrandCount                        int        `json:"brand_count"`
		KeywordPreview                    string     `json:"keyword_preview"`
		BrandPreview                      string     `json:"brand_preview"`
		Platforms                         string     `json:"platforms"`
		CapturesTotal                     int        `json:"captures_total"`
		RecoveryWords                     int        `json:"recovery_words"`
		ClosedWords                       int        `json:"closed_words"`
		HeldPower                         float64    `json:"held_power"`
		CapturesSuccessful                int        `json:"captures_successful"`
		CapturesUnavailable               int        `json:"captures_unavailable"`
		CapturesFinished                  int        `json:"captures_finished"`
		Charged                           float64    `json:"charged"`
		Refunded                          float64    `json:"refunded"`
		Pending                           float64    `json:"pending"`
		CompletedAt                       *time.Time `json:"completed_at"`
	}
	page := db.Table(models.SpecialDiagnosisTask{}.TableName()).
		Select("id, user_id, created_at, unit_price, funding_status").
		Where("tenant_id = ? AND deleted_at IS NULL", tenant)
	tenantScope := l.canViewTenantReports()
	if !tenantScope || input.OwnOnly {
		page = page.Where("user_id = ?", user)
	}
	if input.Before != 0 {
		page = page.Where("id < ?", input.Before)
	}
	if search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
		page = page.Where(`EXISTS (
			SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` x
			WHERE x.task_id = `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+`.id AND x.deleted_at IS NULL AND (x.keyword ILIKE ? OR x.brand ILIKE ?)
		)`, pattern, pattern)
	}
	if platform := input.Platform; platform != "" {
		page = page.Where(`EXISTS (
			SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` x JOIN `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c ON c.word_id = x.id
			WHERE x.task_id = `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+`.id AND x.deleted_at IS NULL AND c.deleted_at IS NULL AND c.platform = ?
		)`, platform)
	}
	if status == "funding" || status == "rejected" {
		page = page.Where("funding_status = ?", status)
	}
	if !input.CreatedFrom.IsZero() {
		page = page.Where("created_at >= ?", input.CreatedFrom)
	}
	if !input.CreatedBefore.IsZero() {
		page = page.Where("created_at < ?", input.CreatedBefore)
	}
	if wordStatusFilter == "" {
		page = page.Order("id DESC").Limit(21)
	}

	query := db.Table("(?) AS t", page).Select(`t.*, w.*, p.*,
		CASE WHEN w.total > 0 AND w.finished = w.total THEN w.last_terminal_at END AS completed_at`).
		Joins(`LEFT JOIN LATERAL (
			SELECT count(*) AS total,
				count(*) FILTER (WHERE x.status IN ('done', 'failed', 'closed')) AS finished,
				count(*) FILTER (WHERE x.status IN ('failed', 'closed')) AS failed,
				count(*) FILTER (WHERE x.status = 'closed') AS closed_words,
				count(*) FILTER (WHERE x.status = 'collecting') AS collecting,
				count(*) FILTER (WHERE x.status IN ('pending', 'running')) AS analyzing,
				coalesce((array_agg(x.keyword ORDER BY x.id))[1], '') AS keyword_preview,
				coalesce(array_to_json((array_agg(x.keyword ORDER BY x.id))[1:3])::text, '[]') AS keyword_samples_json,
				count(DISTINCT nullif(btrim(x.brand), '')) AS brand_count,
				coalesce((array_agg(btrim(x.brand) ORDER BY x.id) FILTER (WHERE btrim(x.brand) <> ''))[1], '') AS brand_preview,
				coalesce(sum(x.input_tokens), 0) AS input_tokens,
				coalesce(sum(x.output_tokens), 0) AS output_tokens,
				coalesce(sum(x.total_tokens), 0) AS total_tokens,
				coalesce(sum(x.model_calls), 0) AS model_calls,
				coalesce(sum(x.usage_reported_calls), 0) AS usage_reported_calls,
				max(x.updated_at) FILTER (WHERE x.status IN ('done', 'failed', 'closed')) AS last_terminal_at
			FROM ` + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + ` x WHERE x.task_id = t.id AND x.deleted_at IS NULL
		) w ON true`).
		Joins(`LEFT JOIN LATERAL (
			SELECT coalesce(string_agg(DISTINCT c.platform, ',' ORDER BY c.platform), '') AS platforms,
				count(*) AS captures_total,
				count(*) FILTER (WHERE c.status IN ('done', 'failed', 'timeout', 'unavailable')) AS captures_finished,
				count(*) FILTER (WHERE c.status = 'unavailable') AS captures_unavailable,
				count(*) FILTER (WHERE c.status = 'done') AS captures_successful,
				t.unit_price * count(*) FILTER (WHERE c.power_status = 2) AS charged,
				t.unit_price * count(*) FILTER (WHERE c.power_status = 3) AS refunded,
				t.unit_price * count(*) FILTER (WHERE c.power_status = 1) AS pending,
				count(DISTINCT x.id) FILTER (WHERE x.status = 'failed' AND c.status = 'done'
					AND c.answer IS NOT NULL AND (t.unit_price = 0 OR c.power_status = 1)) AS recovery_words,
				t.unit_price * count(*) FILTER (WHERE x.status = 'failed' AND c.status = 'done' AND c.power_status = 1) AS held_power
			FROM ` + dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName()) + ` c
			JOIN ` + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + ` x ON x.id = c.word_id AND x.deleted_at IS NULL
			WHERE x.task_id = t.id AND c.deleted_at IS NULL
		) p ON true`)
	if wordStatusFilter != "" {
		query = query.Where(wordStatusFilter).Limit(21)
	}
	rows := make([]summary, 0, 21)
	if err := query.Order("t.id DESC").Scan(&rows).Error; err != nil {
		return diagnosticError("查询专项诊断失败", err)
	}
	var next uint
	if len(rows) > 20 {
		rows = rows[:20]
		next = rows[len(rows)-1].ID
	}
	var names map[uint]string
	if tenantScope {
		ids := make([]uint, 0, len(rows))
		for _, row := range rows {
			if row.UserID != user {
				ids = append(ids, row.UserID)
			}
		}
		names = lookupUserNames(l.Ctx, ids)
	}
	var estimateIDs, incompleteCaptureIDs []uint
	for _, row := range rows {
		if row.FundingStatus == "active" && row.CapturesFinished > row.CapturesSuccessful {
			incompleteCaptureIDs = append(incompleteCaptureIDs, row.ID)
		}
		if row.FundingStatus == "active" && row.Finished < row.Total && row.CapturesTotal > 0 && row.CapturesFinished == row.CapturesTotal {
			estimateIDs = append(estimateIDs, row.ID)
		}
	}
	incompleteCaptures, err := listIncompletePlatformCaptures(db, incompleteCaptureIDs)
	if err != nil {
		return diagnosticError("查询未采集完整的平台失败", err)
	}
	estimates := special.EstimateCompletion(l.Ctx, db, estimateIDs)
	type summaryResponse struct {
		summary
		KeywordSamples      json.RawMessage             `json:"keyword_samples"`
		InitiatorID         uint                        `json:"user_id,omitempty"`
		InitiatorName       string                      `json:"initiator_name,omitempty"`
		IsOwn               bool                        `json:"is_own"`
		EstimatedCompletion *special.CompletionEstimate `json:"estimated_completion,omitempty"`
		IncompletePlatforms []incompletePlatformCapture `json:"incomplete_platforms,omitempty"`
		*models.SpecialDiagnosisTokenUsage
	}
	response := make([]summaryResponse, 0, len(rows))
	for _, row := range rows {
		item := summaryResponse{summary: row, KeywordSamples: json.RawMessage(row.KeywordSamplesJSON), IsOwn: row.UserID == user, IncompletePlatforms: incompleteCaptures[row.ID]}
		if estimate, ok := estimates[row.ID]; ok {
			item.EstimatedCompletion = &estimate
		}
		if tenantScope {
			item.InitiatorID = row.UserID
			item.InitiatorName = names[row.UserID]
			item.SpecialDiagnosisTokenUsage = &item.summary.SpecialDiagnosisTokenUsage
		}
		response = append(response, item)
	}
	return success(map[string]any{"rows": response, "next": next, "can_view_token_usage": tenantScope, "can_view_tenant_reports": tenantScope})
}

type incompletePlatformCapture struct {
	TaskID     uint   `json:"-"`
	Platform   string `json:"platform"`
	Successful int    `json:"successful"`
	Total      int    `json:"total"`
}

func listIncompletePlatformCaptures(db *gorm.DB, ids []uint) (map[uint][]incompletePlatformCapture, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []incompletePlatformCapture
	err := db.Raw(`SELECT w.task_id, c.platform, count(*) FILTER (WHERE c.status = 'done') AS successful, count(*) AS total
		FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w
		JOIN `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c ON c.word_id = w.id AND c.deleted_at IS NULL
		WHERE w.task_id IN ? AND w.deleted_at IS NULL
		GROUP BY w.task_id, c.platform
		HAVING count(*) FILTER (WHERE c.status IN ('done', 'failed', 'timeout', 'unavailable')) = count(*)
		   AND count(*) FILTER (WHERE c.status = 'done') < count(*)
		ORDER BY w.task_id, c.platform`, ids).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	byTask := make(map[uint][]incompletePlatformCapture)
	for _, row := range rows {
		byTask[row.TaskID] = append(byTask[row.TaskID], row)
	}
	return byTask, nil
}
