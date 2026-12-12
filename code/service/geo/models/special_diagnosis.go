package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type SpecialDiagnosisTask struct {
	fit.Model
	TenantID      string     `json:"-" gorm:"type:varchar(22);not null;comment:所属租户ID"`
	UserID        uint       `json:"-" gorm:"type:bigint;not null;comment:发起人用户ID"`
	PlatformID    string     `json:"-" gorm:"type:varchar(64);not null;default:'';comment:发起人平台ID 用于识别算力扣费账户"`
	UnitPrice     float64    `json:"unit_price" gorm:"type:decimal(10,2);not null;default:0;comment:每个关键词每个平台的算力价格快照"`
	FundingStatus string     `json:"funding_status" gorm:"type:varchar(16);not null;default:active;comment:预扣状态 funding预扣中 active可执行 rejected预扣失败"`
	FundingNextAt *time.Time `json:"-" gorm:"type:timestamptz;comment:下次尝试预扣的时间"`
	ModelPoolRun  uint       `json:"-" gorm:"type:bigint;not null;default:0"`
}

func (SpecialDiagnosisTask) TableName() string { return "sourcebuild-geo-special-diagnosis-task" }

type SpecialDiagnosisWord struct {
	fit.Model
	TaskID                     uint       `json:"task_id" gorm:"type:bigint;not null;comment:所属专项诊断任务ID"`
	Keyword                    string     `json:"keyword" gorm:"type:varchar(255);not null;comment:发起时的主关键词或关联问题原文"`
	Brand                      string     `json:"brand" gorm:"type:varchar(255);not null;default:'';comment:发起时的目标品牌"`
	DocumentID                 string     `json:"-" gorm:"type:varchar(22);not null;unique;comment:关键词报告唯一标识"`
	Status                     string     `json:"status" gorm:"type:varchar(16);not null;default:collecting;comment:状态 collecting采集中 pending待生成 running生成中 done已完成 failed未生成 closed已关闭"`
	ReadyAt                    *time.Time `json:"-" gorm:"type:timestamptz;comment:报告最早可领取时间"`
	LeaseUntil                 *time.Time `json:"-" gorm:"type:timestamptz;comment:报告执行租约到期时间"`
	LeaseToken                 string     `json:"-" gorm:"type:varchar(22);comment:本次报告执行租约令牌"`
	SpecialDiagnosisTokenUsage `gorm:"embedded" json:"-"`
	ModelUsageEvents           string `json:"-" gorm:"type:jsonb;not null;default:'[]';comment:模型逐次调用用量明细"`
	FailureReason              string `json:"failure_reason,omitempty" gorm:"type:text;not null;default:''"`
	Report                     string `json:"-" gorm:"type:text;comment:生成的专项诊断报告正文"`
	Attempts                   int    `json:"-" gorm:"type:integer;not null;default:0;comment:报告生成尝试次数"`
}

func (SpecialDiagnosisWord) TableName() string { return "sourcebuild-geo-special-diagnosis-word" }

type SpecialDiagnosisCapture struct {
	fit.Model
	WordID                uint       `json:"word_id" gorm:"type:bigint;not null;uniqueIndex:idx_special_diagnosis_capture_word_platform;comment:所属关键词报告ID"`
	Platform              string     `json:"platform" gorm:"type:varchar(32);not null;uniqueIndex:idx_special_diagnosis_capture_word_platform;comment:AI平台标识"`
	DocumentID            string     `json:"-" gorm:"type:varchar(22);not null;unique;comment:采集明细唯一标识及算力流水业务ID"`
	Status                string     `json:"status" gorm:"type:varchar(16);not null;default:queued;comment:状态 waiting待安排 queued排队中 running采集中 done已采集 failed采集失败 timeout排队超时 unavailable无在线系统设备"`
	AvailableAt           *time.Time `json:"-" gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP;comment:采集最早可领取时间"`
	WaitUntil             *time.Time `json:"-" gorm:"type:timestamptz;not null;comment:最晚允许开始采集的时间"`
	LeaseUntil            *time.Time `json:"-" gorm:"type:timestamptz;comment:采集执行租约到期时间"`
	LeaseToken            string     `json:"-" gorm:"type:varchar(22);comment:本次采集执行租约令牌"`
	Answer                string     `json:"-" gorm:"type:jsonb;comment:AI平台返回的原始回答"`
	PowerStatus           int        `json:"power_status" gorm:"type:smallint;not null;default:0;comment:算力状态 0未预扣或免费 1已冻结或待核对 2已结算 3已退款"`
	PowerNextAt           *time.Time `json:"-" gorm:"type:timestamptz;comment:下次尝试结算或退款的时间"`
	Analysis              string     `json:"-" gorm:"type:jsonb"`
	AnalysisAttempts      int        `json:"-" gorm:"not null;default:0"`
	AnalysisFailureReason string     `json:"-" gorm:"type:text;not null;default:''"`
	CaptureFailureReason  string     `json:"capture_failure_reason,omitempty" gorm:"type:text;not null;default:''"`
	AnalysisNextAt        *time.Time `json:"-"`
	AnalysisLeaseUntil    *time.Time `json:"-"`
	AnalysisLeaseToken    string     `json:"-"`
}

func (SpecialDiagnosisCapture) TableName() string { return "sourcebuild-geo-special-diagnosis-capture" }

type SpecialDiagnosisTokenUsage struct {
	InputTokens        int64 `json:"input_tokens" gorm:"type:bigint;not null;default:0;comment:模型返回的累计输入Token"`
	OutputTokens       int64 `json:"output_tokens" gorm:"type:bigint;not null;default:0;comment:模型返回的累计输出Token"`
	TotalTokens        int64 `json:"total_tokens" gorm:"type:bigint;not null;default:0;comment:模型返回的累计总Token"`
	ModelCalls         int64 `json:"model_calls" gorm:"type:bigint;not null;default:0;comment:报告模型调用次数"`
	UsageReportedCalls int64 `json:"usage_reported_calls" gorm:"type:bigint;not null;default:0;comment:返回Token用量的模型调用次数"`
}
