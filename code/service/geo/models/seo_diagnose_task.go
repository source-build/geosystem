package models

import "time"

type SEODiagnoseTask struct {
	ID               uint       `json:"id" gorm:"primaryKey;type:bigint;comment:任务id"`
	TenantID         string     `json:"tenant_id" gorm:"type:varchar(64);not null;comment:租户id"`
	UserID           uint       `json:"user_id" gorm:"type:bigint;not null;comment:用户id"`
	PlatformID       string     `json:"-" gorm:"type:varchar(64);not null;default:''"`
	Power            float64    `json:"power" gorm:"type:decimal(10,2);not null;default:0"`
	PowerFrozen      bool       `json:"-" gorm:"not null;default:false"`
	PowerSettled     bool       `json:"-" gorm:"not null;default:false"`
	Status           int        `json:"status" gorm:"type:smallint;not null;default:0;comment:状态 0排队 1执行 2完成 3部分成功 4失败"`
	Website          string     `json:"website" gorm:"type:varchar(2048);not null;comment:规范化官网地址"`
	BrandName        string     `json:"brand_name" gorm:"type:varchar(100);not null;default:'';comment:品牌名称"`
	Engine           string     `json:"engine" gorm:"type:varchar(20);not null;comment:搜索引擎"`
	Keywords         string     `json:"keywords" gorm:"type:jsonb;not null;default:'[]';comment:关键词列表"`
	TrackedURLs      string     `json:"tracked_urls" gorm:"type:jsonb;not null;default:'[]';comment:跟踪地址列表"`
	ResultLimit      int        `json:"result_limit" gorm:"type:integer;not null;default:10;comment:结果深度"`
	TotalQueries     int        `json:"total_queries" gorm:"type:integer;not null;default:0;comment:总查询数含品牌"`
	CompletedQueries int        `json:"completed_queries" gorm:"type:integer;not null;default:0;comment:成功查询数含品牌"`
	FailedQueries    int        `json:"failed_queries" gorm:"type:integer;not null;default:0;comment:失败查询数含品牌"`
	ErrorMessage     string     `json:"error_message" gorm:"type:varchar(1000);not null;default:'';comment:失败说明"`
	Report           string     `json:"report" gorm:"type:jsonb;not null;default:'{}';comment:检测报告"`
	CompareKey       string     `json:"-" gorm:"type:varchar(64);not null;comment:历史比较输入指纹"`
	Attempts         int        `json:"-" gorm:"type:integer;not null;default:0;comment:执行尝试次数"`
	LeaseUntil       *time.Time `json:"-" gorm:"type:timestamptz;comment:执行租约期限"`
	DispatchedAt     *time.Time `json:"-" gorm:"type:timestamptz;comment:最近投递时间"`
	CreatedAt        time.Time  `json:"created_at" gorm:"type:timestamptz;not null;comment:创建时间"`
	StartedAt        *time.Time `json:"started_at" gorm:"type:timestamptz;comment:开始时间"`
	CompletedAt      *time.Time `json:"completed_at" gorm:"type:timestamptz;comment:结束时间"`
}

func (SEODiagnoseTask) TableName() string { return "sourcebuild-geo-seo-diagnose-task" }
