package specialdiagnosis

import (
	"context"
	"encoding/json"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"sourcebuild.cn/code/microservices/geo/models"
)

func (w *Worker) comparePreviousReport(ctx context.Context, word models.SpecialDiagnosisWord, current models.SpecialDiagnosisMetrics) (*models.SpecialDiagnosisComparison, error) {
	var previous []models.SpecialDiagnosisWord
	err := w.DB.WithContext(ctx).Raw(`
		WITH platform_sample AS (
		  SELECT array_agg(platform ORDER BY platform) AS selected,
		         array_agg(platform ORDER BY platform) FILTER (WHERE status = 'done') AS successful
		  FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` WHERE word_id = ? AND deleted_at IS NULL
		)
		SELECT p.id, p.task_id, p.report
		FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` p
		JOIN `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+` t ON t.id = p.task_id AND t.deleted_at IS NULL
		JOIN `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+` owner ON owner.id = ? AND owner.deleted_at IS NULL
		CROSS JOIN platform_sample s
		WHERE p.task_id < owner.id AND p.deleted_at IS NULL AND p.status = 'done'
		  AND p.keyword = ? AND p.brand = ? AND t.tenant_id = owner.tenant_id AND t.user_id = owner.user_id
		  AND EXISTS (
		    SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c WHERE c.word_id = p.id AND c.deleted_at IS NULL
		    HAVING array_agg(c.platform ORDER BY c.platform) = s.selected
		       AND array_agg(c.platform ORDER BY c.platform) FILTER (WHERE c.status = 'done') = s.successful
		  )
		ORDER BY p.task_id DESC, p.id DESC LIMIT 10`, word.ID, word.TaskID, word.Keyword, word.Brand).
		Scan(&previous).Error
	if err != nil {
		return nil, err
	}
	for _, candidate := range previous {
		var baseline models.SpecialDiagnosisReport
		if err := json.Unmarshal([]byte(candidate.Report), &baseline); err != nil || baseline.Version != 3 {
			continue
		}
		return &models.SpecialDiagnosisComparison{
			TaskID: candidate.TaskID, WordID: candidate.ID,
			MentionRateChange:    current.MentionRate - baseline.Metrics.MentionRate,
			RecommendedChange:    current.Recommended - baseline.Metrics.Recommended,
			TargetOfficialChange: current.TargetOfficialPlatforms - baseline.Metrics.TargetOfficialPlatforms,
			AlternativeChange:    current.AlternativePlatforms - baseline.Metrics.AlternativePlatforms,
		}, nil
	}
	return nil, nil
}
