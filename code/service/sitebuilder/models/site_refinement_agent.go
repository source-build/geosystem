package models

import "github.com/source-build/go-fit"

type SiteRefinementSession struct {
	fit.Model
	ProjectID           uint    `json:"project_id,omitempty" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID            string  `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID       uint    `json:"creator_user_id,omitempty" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	BaseRevisionID      uint    `json:"base_revision_id,omitempty" gorm:"type:bigint;not null;comment:基线版本ID"`
	BaseBuildID         uint    `json:"base_build_id,omitempty" gorm:"type:bigint;not null;comment:基线构建ID"`
	PricePerMillion     float64 `json:"price_per_million,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:每百万Token算力单价快照"`
	KnowledgeSnapshot   string  `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:知识库快照"`
	PromptTokens        int64   `json:"prompt_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:累计输入Token数"`
	CompletionTokens    int64   `json:"completion_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:累计输出Token数"`
	TotalTokens         int64   `json:"total_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:累计总Token数"`
	DeductAmount        float64 `json:"deduct_amount,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:累计结算算力"`
	ConfirmedBuildID    *uint   `json:"confirmed_build_id,omitempty" gorm:"type:bigint;comment:确认生成的构建ID"`
	ConfirmedRevisionID *uint   `json:"confirmed_revision_id,omitempty" gorm:"type:bigint;comment:确认生成的版本ID"`
	ErrorMessage        string  `json:"error_message,omitempty" gorm:"type:text;not null;default:'';comment:会话错误信息"`

	Status string `json:"status,omitempty" gorm:"type:varchar(32);not null;comment:会话状态(active可优化/running任务执行中/billing_pending待结算/confirming待重试确认/confirming_running确认执行中/cleanup_pending待清理/confirmed已确认/discarded已放弃/stale基线失效)"`
}

func (SiteRefinementSession) TableName() string { return "sourcebuild-geo-site-refinement-session" }

type SiteRefinementPage struct {
	fit.Model
	SessionID        uint   `json:"session_id,omitempty" gorm:"type:bigint;not null;uniqueIndex:idx_refinement_session_page;comment:优化会话ID"`
	PageID           string `json:"page_id,omitempty" gorm:"type:varchar(100);not null;uniqueIndex:idx_refinement_session_page;comment:页面标识"`
	StoragePath      string `json:"storage_path,omitempty" gorm:"type:varchar(255);not null;comment:页面相对存储路径"`
	SourceKey        string `json:"source_key,omitempty" gorm:"type:varchar(512);not null;comment:基线页面OSS存储键"`
	SourceChecksum   string `json:"source_checksum,omitempty" gorm:"type:varchar(128);not null;comment:基线页面SHA256校验和"`
	CandidateHTML    string `json:"candidate_html,omitempty" gorm:"type:text;not null;default:'';comment:当前候选页面HTML(为空时使用基线页面)"`
	SourceJSKey      string `json:"source_js_key,omitempty" gorm:"type:varchar(512);not null;default:'';comment:基线页面脚本OSS存储键"`
	SourceJSChecksum string `json:"source_js_checksum,omitempty" gorm:"type:varchar(128);not null;default:'';comment:基线页面脚本SHA256校验和"`
	CandidateJS      string `json:"candidate_js,omitempty" gorm:"type:text;not null;default:'';comment:当前候选页面脚本"`
	CandidateJSSet   bool   `json:"candidate_js_set" gorm:"type:boolean;not null;default:false;comment:脚本候选已设置标识，为真且内容为空表示清空"`
}

func (SiteRefinementPage) TableName() string { return "sourcebuild-geo-site-refinement-page" }

type SiteRefinementTurn struct {
	fit.Model
	SessionID      uint   `json:"session_id,omitempty" gorm:"type:bigint;not null;index;comment:优化会话ID"`
	IdempotencyKey string `json:"-" gorm:"type:varchar(128);not null;uniqueIndex:idx_refinement_turn_key;comment:指令幂等键"`
	Prompt         string `json:"prompt,omitempty" gorm:"type:text;not null;comment:用户优化指令"`
	Response       string `json:"response,omitempty" gorm:"type:text;not null;default:'';comment:Agent回复与处理说明"`
	Status         string `json:"status,omitempty" gorm:"type:varchar(32);not null;comment:指令状态(queued排队中/running执行中/completed已完成/failed失败)"`
	ErrorMessage   string `json:"error_message,omitempty" gorm:"type:text;not null;default:'';comment:指令执行错误信息"`
}

func (SiteRefinementTurn) TableName() string { return "sourcebuild-geo-site-refinement-turn" }

type SiteRefinementCall struct {
	fit.Model
	SessionID        uint    `json:"session_id,omitempty" gorm:"type:bigint;not null;index;comment:优化会话ID"`
	TurnID           uint    `json:"turn_id,omitempty" gorm:"type:bigint;not null;index;comment:优化指令ID"`
	PricePerMillion  float64 `json:"price_per_million,omitempty" gorm:"type:numeric(12,2);not null;comment:每百万Token算力单价快照"`
	ReservedAmount   float64 `json:"reserved_amount,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:预占算力"`
	ConsumedAmount   float64 `json:"consumed_amount,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:实际消耗算力"`
	ReturnedAmount   float64 `json:"returned_amount,omitempty" gorm:"type:numeric(12,2);not null;default:0;comment:退回算力"`
	PromptTokens     int64   `json:"prompt_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:本次调用输入Token数"`
	CompletionTokens int64   `json:"completion_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:本次调用输出Token数"`
	TotalTokens      int64   `json:"total_tokens,omitempty" gorm:"type:bigint;not null;default:0;comment:本次调用总Token数"`
	BillingStatus    string  `json:"billing_status,omitempty" gorm:"type:varchar(32);not null;comment:账务状态(created已创建/reserve_pending预占待核对/reserved已预占/usage_recorded已记录用量/consumed已划扣/returned已退差/settled已结清/unknown待人工核账)"`
	BillingError     string  `json:"billing_error,omitempty" gorm:"type:text;not null;default:'';comment:账务错误信息"`
	ReviewedBy       uint    `json:"reviewed_by,omitempty" gorm:"type:bigint;not null;default:0;comment:核账管理员用户ID"`
	ReviewNote       string  `json:"review_note,omitempty" gorm:"type:varchar(500);not null;default:'';comment:人工核账结论"`
}

func (SiteRefinementCall) TableName() string { return "sourcebuild-geo-site-refinement-call" }
