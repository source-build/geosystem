package models

import "github.com/source-build/go-fit"

type SiteRevision struct {
	fit.Model
	ProjectID     uint   `json:"project_id,omitempty" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	BuildID       uint   `json:"build_id,omitempty" gorm:"type:bigint;not null;default:0;uniqueIndex;comment:产生该版本的构建任务ID"`
	TenantID      string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID uint   `json:"creator_user_id,omitempty" gorm:"type:bigint;not null;comment:创建用户ID"`
	Version       uint   `json:"version,omitempty" gorm:"type:bigint;not null;comment:版本号"`
	SourceType    string `json:"source_type,omitempty" gorm:"type:varchar(32);not null;comment:来源类型"`
	SiteSpec      string `json:"site_spec,omitempty" gorm:"type:jsonb;not null;comment:站点模块定义"`
	DynamicData   string `json:"dynamic_data,omitempty" gorm:"type:jsonb;not null;default:'{\"schema_version\":1,\"pages\":[]}';comment:动态模块配置快照"`
	SiteSettings  string `json:"site_settings,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:站点设置快照"`
	SourceRefs    string `json:"source_refs,omitempty" gorm:"type:jsonb;not null;default:'[]';comment:知识来源引用"`
	ChangeSummary string `json:"change_summary,omitempty" gorm:"type:varchar(255);not null;default:'';comment:变更摘要"`
}

func (SiteRevision) TableName() string {
	return "sourcebuild-geo-site-revision"
}
