package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
)

type SiteBuild struct {
	fit.Model
	ProjectID             uint                      `json:"project_id,omitempty" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID              string                    `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID         uint                      `json:"creator_user_id,omitempty" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	KnowledgeBaseID       *uint                     `json:"knowledge_base_id,omitempty" gorm:"type:bigint;comment:Geo知识库ID"`
	KnowledgeSnapshot     string                    `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:知识库快照"`
	InputSnapshot         string                    `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:构建输入快照"`
	SitePlan              string                    `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:AI全站规划，全站创作蓝图，后续逐页生成时使用这份规划"`
	AIMetadata            string                    `json:"ai_metadata,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:AI生成元数据"`
	Attempt               uint                      `json:"attempt,omitempty" gorm:"type:bigint;not null;default:1;comment:构建尝试次数"`
	IdempotencyKey        string                    `json:"-" gorm:"type:varchar(128);not null;default:'';comment:幂等键"`
	RequestHash           string                    `json:"-" gorm:"type:varchar(64);not null;default:'';comment:构建请求幂等指纹"`
	RequestedInstructions string                    `json:"requested_instructions,omitempty" gorm:"type:text;not null;default:'';comment:生成要求"`
	DeductAmount          float64                   `json:"deduct_amount,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:构建算力快照"`
	BillingStatus         string                    `json:"billing_status,omitempty" gorm:"type:varchar(32);not null;default:'free';index;comment:账务状态"`
	BillingError          string                    `json:"billing_error,omitempty" gorm:"type:text;not null;default:'';comment:账务异常"`
	ErrorCode             string                    `json:"error_code,omitempty" gorm:"type:varchar(64);not null;default:'';comment:错误编码"`
	ErrorMessage          string                    `json:"error_message,omitempty" gorm:"type:text;not null;default:'';comment:错误信息"`
	ExecutionVersion      int                       `json:"-" gorm:"type:integer;not null;default:0;index;comment:执行协议版本0历史1可恢复"`
	ResumeFromBuildID     uint                      `json:"resume_from_build_id,omitempty" gorm:"type:bigint;not null;default:0;index;comment:续建来源任务ID"`
	LeaseToken            string                    `json:"-" gorm:"type:varchar(64);not null;default:'';comment:执行租约令牌"`
	LeaseExpiresAt        *time.Time                `json:"-" gorm:"type:timestamptz;index;comment:执行租约到期时间"`
	NextRunAt             *time.Time                `json:"next_run_at,omitempty" gorm:"type:timestamptz;index;comment:下次恢复时间"`
	DeadlineAt            *time.Time                `json:"deadline_at,omitempty" gorm:"type:timestamptz;comment:执行截止时间"`
	ResumeExpiresAt       *time.Time                `json:"resume_expires_at,omitempty" gorm:"type:timestamptz;comment:失败成果保留到期时间"`
	RecoveryCount         int                       `json:"recovery_count" gorm:"type:integer;not null;default:0;comment:自动中断恢复次数"`
	BillingAttempts       int                       `json:"-" gorm:"type:integer;not null;default:0;comment:账务恢复尝试次数"`
	ModelBinding          string                    `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:冻结模型标识"`
	ArtifactPrefix        string                    `json:"-" gorm:"type:varchar(512);not null;default:'';comment:已提交产物对象前缀"`
	TotalPages            int                       `json:"total_pages" gorm:"type:integer;not null;default:0;comment:冻结页面总数"`
	SavedPages            int                       `json:"saved_pages" gorm:"type:integer;not null;default:0;comment:已验证保存页数"`
	CurrentPage           string                    `json:"current_page,omitempty" gorm:"type:varchar(128);not null;default:'';comment:当前页面标识"`
	CurrentOperation      string                    `json:"current_operation,omitempty" gorm:"type:varchar(64);not null;default:'';comment:当前处理动作"`
	Status                bizstatus.SiteBuildStatus `json:"status,omitempty" gorm:"type:varchar(32);not null;index;comment:构建状态"`
}

func (SiteBuild) TableName() string {
	return "sourcebuild-geo-site-build"
}

type SiteBuildEvent struct {
	fit.Model
	BuildID uint                      `json:"build_id,omitempty" gorm:"type:bigint;not null;index;comment:构建任务ID"`
	Status  bizstatus.SiteBuildStatus `json:"status,omitempty" gorm:"type:varchar(32);not null;comment:构建状态"`
	Message string                    `json:"message,omitempty" gorm:"type:varchar(255);not null;default:'';comment:状态说明"`
}

func (SiteBuildEvent) TableName() string {
	return "sourcebuild-geo-site-build-event"
}
