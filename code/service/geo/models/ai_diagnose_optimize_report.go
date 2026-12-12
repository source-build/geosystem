package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
)

type AIDiagnoseOptimizeReport struct {
	fit.Model
	TenantID       string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;comment:租户id"`
	UserID         uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	DiagnoseTaskID uint   `json:"diagnose_task_id,omitempty" gorm:"type:bigint;not null;comment:AI诊断任务id(关联MySQL ai_diagnose_task)"`
	SourceReportID string `json:"source_report_id,omitempty" gorm:"type:varchar(64);comment:ES诊断报告id"`

	Status             bizstatus.AIDiagnoseOptimizeReportStatus `json:"status,omitempty" gorm:"type:smallint;not null;default:1;comment:报告状态 1待生成 2生成中 3已完成 4生成失败"`
	QueuedAt           *time.Time                               `json:"queued_at,omitempty" gorm:"type:timestamptz;comment:进入生成队列时间"`
	StartedAt          *time.Time                               `json:"started_at,omitempty" gorm:"type:timestamptz;comment:开始生成时间"`
	GeneratedAt        *time.Time                               `json:"generated_at,omitempty" gorm:"type:timestamptz;comment:生成完成时间"`
	FailedAt           *time.Time                               `json:"failed_at,omitempty" gorm:"type:timestamptz;comment:生成失败时间"`
	FailureReason      string                                   `json:"failure_reason,omitempty" gorm:"type:varchar(1000);comment:最近一次生成失败原因"`
	RetryCount         uint8                                    `json:"retry_count,omitempty" gorm:"type:smallint;not null;default:0;comment:生成重试次数"`
	GenerationProgress uint8                                    `json:"generation_progress" gorm:"type:smallint;not null;default:0;comment:报告生成进度(0-100)"`

	Power             float64                                       `json:"power,omitempty" gorm:"type:decimal(12,2);not null;default:0;comment:优化报告算力快照"`
	PowerStatus       bizstatus.AIDiagnoseOptimizeReportPowerStatus `json:"power_status,omitempty" gorm:"type:smallint;not null;default:1;comment:算力状态 1待冻结 2冻结中 3已冻结 4扣除中 5已扣除 6退回中 7已退回 8处理异常"`
	PowerActionID     string                                        `json:"power_action_id,omitempty" gorm:"type:varchar(64);comment:当前算力动作幂等id"`
	PowerErrorMessage string                                        `json:"power_error_message,omitempty" gorm:"type:varchar(1000);comment:最近一次算力操作失败原因"`
	PowerFrozenAt     *time.Time                                    `json:"power_frozen_at,omitempty" gorm:"type:timestamptz;comment:算力冻结完成时间"`
	PowerDeductedAt   *time.Time                                    `json:"power_deducted_at,omitempty" gorm:"type:timestamptz;comment:算力扣除完成时间"`
	PowerReturnedAt   *time.Time                                    `json:"power_returned_at,omitempty" gorm:"type:timestamptz;comment:算力退回完成时间"`

	PromptTokenCount     int    `json:"prompt_token_count,omitempty" gorm:"type:integer;not null;default:0;comment:提示词token数"`
	CompletionTokenCount int    `json:"completion_token_count,omitempty" gorm:"type:integer;not null;default:0;comment:生成内容token数"`
	TotalTokenCount      int    `json:"total_token_count,omitempty" gorm:"type:integer;not null;default:0;comment:总token数"`
	Summary              string `json:"summary,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:优化报告概览"`
	CitationGaps         string `json:"citation_gaps,omitempty" gorm:"type:jsonb;not null;default:'[]';comment:引用缺口"`
	ContentAssets        string `json:"content_assets,omitempty" gorm:"type:jsonb;not null;default:'[]';comment:内容资产建议"`
	AuthorityPlan        string `json:"authority_plan,omitempty" gorm:"type:jsonb;not null;default:'[]';comment:权威建设计划"`
	ExecutionPlan        string `json:"execution_plan,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:执行计划"`
	Extensions           string `json:"extensions,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:报告扩展字段(预留,不改动表结构时新增报告模块用)"`
}

func (AIDiagnoseOptimizeReport) TableName() string {
	return "sourcebuild-geo-ai-diagnose-optimize-report"
}
