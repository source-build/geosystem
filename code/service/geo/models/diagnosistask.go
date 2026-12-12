package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
)

type AIDiagnoseTask struct {
	fit.Model                        // 主键、创建时间、更新时间和软删除时间。
	TenantID              string     `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;comment:租户id"`                                  // 任务所属租户 ID。
	UserID                uint       `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`                                        // 任务发起人 ID。
	QuestionTokenCount    int        `json:"question_token_count,omitempty" gorm:"type:bigint;not null;default:0;comment:生成问题描述所消耗的 token 数量"`  // 问题生成用量，单位 token。
	TotalTokenCount       int        `json:"total_token_count,omitempty" gorm:"type:bigint;not null;default:0;comment:任务总 token 数量"`            // 任务总用量，单位 token。
	UserPlatformID        string     `json:"user_platform_id,omitempty" gorm:"type:varchar(22);comment:用户平台id"`                                 // 发起人的平台 ID。
	ClientDeviceCode      string     `json:"client_device_code,omitempty" gorm:"type:varchar(128);comment:客户端设备码"`                              // 执行任务的客户端设备码。
	ClientDeviceEnv       string     `json:"client_device_env,omitempty" gorm:"type:varchar(24);comment:客户端设备环境"`                               // 客户端运行环境。
	Name                  string     `json:"name,omitempty" gorm:"type:varchar(100);not null;comment:品牌名称"`                                     // 诊断品牌名称。
	IndustryKeywords      string     `json:"industry_keywords,omitempty" gorm:"type:varchar(255);comment:行业关键词"`                                // 以逗号分隔的行业关键词。
	AiPlatforms           string     `json:"ai_platforms,omitempty" gorm:"type:varchar(255);comment:检测的AI平台，多个用逗号隔开"`                           // 以逗号分隔的诊断平台。
	CityCode              int64      `json:"city_code,omitempty" gorm:"type:bigint;comment:诊断城市行政代码"`                                           // 诊断目标城市的行政区划代码。
	CityName              string     `json:"city_name,omitempty" gorm:"type:varchar(32);comment:诊断城市名称"`                                        // 诊断目标城市名称。
	DiagnoseResultOptions uint8      `json:"diagnose_result_options,omitempty" gorm:"type:smallint;not null;comment:诊断结果选项 1:仅查看诊断结果 2:生成建议报告"` // 结果选项：1 表示查看结果，2 表示生成建议报告。
	TaskPrice             float64    `json:"task_price,omitempty" gorm:"type:decimal(10,2);not null;comment:诊断任务定价(元)"`                         // 诊断任务定价，单位元。
	SuggestReportPrice    float64    `json:"suggest_report_price,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:生成建议报告的定价(元)"`  // 建议报告定价，单位元。
	ConsumptionAmount     float64    `json:"consumption_amount,omitempty" gorm:"type:decimal(10,2);not null;comment:消耗金额(元)"`                   // 任务实际消耗金额，单位元。
	SubmitTime            *time.Time `json:"submit_time,omitempty" gorm:"type:timestamptz;comment:提交时间"`                                        // 任务提交时间。
	ServerQueueStartTime  *time.Time `json:"server_queue_start_time,omitempty" gorm:"type:timestamptz;comment:服务端开始排队时间"`                       // 服务端入队时间。
	ClientQueueStartTime  *time.Time `json:"client_queue_start_time,omitempty" gorm:"type:timestamptz;comment:客户端开始排队时间"`                       // 客户端入队时间。
	TaskStartTime         *time.Time `json:"task_start_time,omitempty" gorm:"type:timestamptz;comment:开始处理任务时间"`                                // 开始执行时间。
	FinishTime            *time.Time `json:"finish_time,omitempty" gorm:"type:timestamptz;comment:结束时间"`                                        // 任务结束时间。
	ExceptionReason       string     `json:"exception_reason,omitempty" gorm:"type:varchar(255);comment:异常原因"`                                  // 取消或失败原因。
	IsSettled             bool       `json:"is_settled,omitempty" gorm:"type:boolean;not null;comment:是否已完成分账"`                                 // 是否已完成结算。
	SettledTime           *time.Time `json:"settled_time,omitempty" gorm:"type:timestamptz;comment:分账时间"`                                       // 完成结算的时间。
	IsTimeoutWait         uint8      `json:"is_timeout_wait,omitempty" gorm:"type:smallint;comment:是否超时等待 1:是"`                                 // 是否处于超时等待：1 表示是。
	CurrentProgress       uint8      `json:"current_progress,omitempty" gorm:"type:smallint;default:0;comment:当前AI分析进度 当前/总的AI平台数量"`            // 已经返回结果的平台数量。

	ExceptionStage uint8                          `json:"exception_stage,omitempty" gorm:"type:smallint;not null;default:0;comment:异常阶段"`                                                             // 发生异常的处理阶段，0 表示未记录。
	Status         bizstatus.AIDiagnoseTaskStatus `json:"status,omitempty" gorm:"type:smallint;not null;default:1;comment:状态 1:已提交 2:服务端排队中 3:客户端排队中 4:任务处理中 5:取消订单&已退款 6:服务异常&已退款 7:处理完成 9:生成诊断报告中"` // 任务执行状态，取值见 bizstatus.AIDiagnoseTaskStatus。
	SubStatus      uint8                          `json:"sub_status,omitempty" gorm:"type:smallint;not null;default:0;comment:子状态"`                                                                   // 辅助任务状态，0 表示未设置。
}

func (AIDiagnoseTask) TableName() string {
	return "sourcebuild-geo-ai-diagnose-task"
}
