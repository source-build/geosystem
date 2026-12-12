package specialdiagnosis

import (
	"errors"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/geo/models"
)

var ErrReportRecoveryUnavailable = errors.New("该任务当前没有可处理的报告失败记录")

func ResolveFailedReports(db *gorm.DB, tenant string, user, taskID uint, refund bool) (int64, error) {
	var affected int64
	err := db.Transaction(func(tx *gorm.DB) error {
		var task models.SpecialDiagnosisTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ? AND user_id = ?", taskID, tenant, user).Take(&task).Error; err != nil {
			return err
		}
		if task.FundingStatus != "active" {
			return ErrReportRecoveryUnavailable
		}
		var unfinished int64
		if err := tx.Model(&models.SpecialDiagnosisWord{}).Where("task_id = ? AND status NOT IN ?", taskID, []string{"done", "failed", "closed"}).
			Count(&unfinished).Error; err != nil {
			return err
		}
		if unfinished > 0 {
			return ErrReportRecoveryUnavailable
		}
		updates := map[string]any{"status": "closed", "ready_at": nil}
		if !refund {
			updates = map[string]any{"status": "pending", "ready_at": gorm.Expr("now()"), "attempts": 0, "failure_reason": ""}
		}
		captures := tx.Model(&models.SpecialDiagnosisCapture{}).Select("1").
			Where("word_id = "+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+".id AND status = 'done' AND answer IS NOT NULL AND (? = 0 OR power_status = 1)", task.UnitPrice)
		failedWords := tx.Model(&models.SpecialDiagnosisWord{}).Select(dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+".id").
			Where("task_id = ? AND status = 'failed' AND EXISTS (?)", taskID, captures)
		if !refund {
			if err := tx.Model(&models.SpecialDiagnosisCapture{}).
				Where("word_id IN (?) AND status = 'done' AND analysis IS NULL", failedWords).
				Updates(map[string]any{"analysis_attempts": 0, "analysis_failure_reason": "", "analysis_next_at": nil, "analysis_lease_until": nil, "analysis_lease_token": ""}).Error; err != nil {
				return err
			}
		}
		result := tx.Model(&models.SpecialDiagnosisWord{}).Where("task_id = ? AND status = 'failed' AND EXISTS (?)", taskID, captures).
			Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		affected = result.RowsAffected
		if affected == 0 {
			return ErrReportRecoveryUnavailable
		}
		if !refund {
			return tx.Model(&task).UpdateColumn("model_pool_run", gorm.Expr("model_pool_run + 1")).Error
		}
		return nil
	})
	return affected, err
}
