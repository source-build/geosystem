package aidiagnose

import (
	"time"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
)

// diagnosisReportListDocument 仅取列表需要的字段，保留显式 null 并省略不存在的字段。
const diagnosisReportListDocument = `(SELECT jsonb_object_agg(fields.key, document -> fields.key)
	FROM unnest(ARRAY[
		'task_id', 'report_id', 'status', 'total_answers',
		'brand_mention_rate', 'brand_avg_position', 'brand_first_count', 'brand_top3_count',
		'context_distribution', 'platform_summary', 'executive_summary', 'industry_keywords',
		'handle_fail_ais', 'answers', 'direct_question_analysis', 'ai_duration_sec'
	]) AS fields(key)
	WHERE jsonb_exists(document, fields.key)) AS document`

// latestDiagnosisReports 仅用于已校验任务权限的调用；同一任务有多份报告时按时间和报告 ID 稳定选取。
func latestDiagnosisReports(pg *gorm.DB) *gorm.DB {
	return pg.Model(&models.DiagnosisReportRow{}).Order("created_at DESC, report_id DESC")
}

// findDiagnosisReport 按已授权的任务 ID 查询报告，找不到时返回 found=false 而不是查询错误。
func findDiagnosisReport(pg *gorm.DB, taskID uint) (row models.DiagnosisReportRow, found bool, err error) {
	tx := latestDiagnosisReports(pg).Select("report_id, document").Where("task_id = ?", taskID).Limit(1).Find(&row)
	return row, tx.RowsAffected != 0, tx.Error
}

// markDiagnosisReportCancelled 原子更新最新报告；缺少报告或报告已完成时不修改。
func markDiagnosisReportCancelled(pg *gorm.DB, taskID uint, finishedAt time.Time) error {
	latestReportID := latestDiagnosisReports(pg).Select("report_id").Where("task_id = ?", taskID).Limit(1)
	return pg.Model(&models.DiagnosisReportRow{}).
		Where("report_id = (?) AND document ->> 'status' IS DISTINCT FROM 'completed'", latestReportID).
		UpdateColumn("document", gorm.Expr(`jsonb_set(jsonb_set(document, '{status}', '"cancelled"'), '{finished_at}', to_jsonb(CAST(? AS text)))`, finishedAt.Format(time.RFC3339Nano))).Error
}
