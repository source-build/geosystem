package models

import (
	"github.com/source-build/go-fit"
)

type KnowledgeBase struct {
	fit.Model
	TenantID           string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID             uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	Name               string `json:"name,omitempty" gorm:"type:varchar(64);comment:知识库名称"`
	CompanyName        string `json:"company_name,omitempty" gorm:"type:varchar(100);comment:公司全称"`
	BrandName          string `json:"brand_name,omitempty" gorm:"type:varchar(100);comment:品牌简称"`
	BrandKeywords      string `json:"brand_keywords,omitempty" gorm:"type:varchar(255);comment:品牌命中词(逗号隔开)"`
	CreationDirections string `json:"creation_directions,omitempty" gorm:"type:varchar(500);comment:创作方向(多选,逗号隔开)"`
	CopywritingTypes   string `json:"copywriting_types,omitempty" gorm:"type:varchar(500);comment:文案类型(多选,逗号隔开)"`

	Modules             *string `json:"-" gorm:"type:jsonb;comment:图文模块"`
	ReferencedCount     int     `json:"referenced_count,omitempty" gorm:"type:integer;not null;default:0;comment:被引用次数"`
	ReferencedTaskCount int     `json:"referenced_task_count,omitempty" gorm:"type:integer;not null;default:0;comment:正在被引用的任务数量(删除时需要检查是否为0)"`
}

func (KnowledgeBase) TableName() string {
	return "sourcebuild-geo-knowledge-base"
}
