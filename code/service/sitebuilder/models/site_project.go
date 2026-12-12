package models

import "github.com/source-build/go-fit"

type SiteProject struct {
	fit.Model
	TenantID            string  `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;uniqueIndex:uk_site_project_active_slug,priority:1,where:deleted_at IS NULL;uniqueIndex:uk_site_project_create_request,priority:1,where:create_request_key IS NOT NULL;comment:租户ID"`
	CreatorUserID       uint    `json:"creator_user_id,omitempty" gorm:"type:bigint;not null;index;uniqueIndex:uk_site_project_create_request,priority:2;comment:创建用户ID"`
	Name                string  `json:"name,omitempty" gorm:"type:varchar(100);not null;comment:站点名称"`
	Slug                string  `json:"slug,omitempty" gorm:"type:varchar(100);not null;uniqueIndex:uk_site_project_active_slug,priority:2;comment:预览域名标识"`
	SiteType            string  `json:"site_type,omitempty" gorm:"type:varchar(32);not null;comment:站点类型"`
	TemplateCode        string  `json:"template_code,omitempty" gorm:"type:varchar(64);not null;comment:模板编码"`
	SourceTemplateID    *uint   `json:"source_template_id,omitempty" gorm:"type:bigint;index;comment:来源模板ID"`
	TemplateName        string  `json:"template_name,omitempty" gorm:"type:varchar(100);not null;default:'';comment:来源模板名称快照"`
	TemplateSource      string  `json:"template_source,omitempty" gorm:"type:varchar(16);not null;default:'';comment:模板来源 system系统 user用户"`
	TemplateDynamicData string  `json:"template_dynamic_data,omitempty" gorm:"type:jsonb;not null;default:'{\"schema_version\":1,\"pages\":[]}';comment:模板待配置动态模块蓝图"`
	CreateRequestKey    *string `json:"-" gorm:"type:varchar(128);uniqueIndex:uk_site_project_create_request,priority:3;comment:模板创建项目幂等键"`
	CreateRequestHash   string  `json:"-" gorm:"type:varchar(64);not null;default:'';comment:模板创建请求摘要"`
	KnowledgeBaseID     *uint   `json:"knowledge_base_id,omitempty" gorm:"type:bigint;comment:Geo知识库ID"`
	CurrentRevisionID   *uint   `json:"current_revision_id,omitempty" gorm:"type:bigint;comment:最新构建版本ID"`
	PublishedRevisionID *uint   `json:"published_revision_id,omitempty" gorm:"type:bigint;index;comment:当前发布版本ID"`
	LogoText            string  `json:"logo_text,omitempty" gorm:"type:varchar(60);not null;default:'';comment:Logo文案"`
	LogoImageKey        string  `json:"logo_image_key,omitempty" gorm:"type:varchar(255);not null;default:'';comment:Logo图片key"`
	FaviconKey          string  `json:"favicon_key,omitempty" gorm:"type:varchar(255);not null;default:'';comment:站点图标key"`
	SeoTitle            string  `json:"seo_title,omitempty" gorm:"type:varchar(100);not null;default:'';comment:SEO标题"`
	SeoDescription      string  `json:"seo_description,omitempty" gorm:"type:varchar(255);not null;default:'';comment:SEO描述"`
	ContactButtonText   string  `json:"contact_button_text,omitempty" gorm:"type:varchar(30);not null;default:'';comment:转化按钮文案"`
	PrimaryColor        string  `json:"primary_color,omitempty" gorm:"type:varchar(16);not null;default:'';comment:主题色"`
	VisualStyle         string  `json:"visual_style,omitempty" gorm:"type:varchar(64);not null;default:'';comment:视觉风格"`
	DynamicData         string  `json:"dynamic_data,omitempty" gorm:"type:jsonb;not null;default:'{\"schema_version\":1,\"pages\":[]}';comment:动态模块草稿配置"`
	DraftData           string  `json:"draft_data,omitempty" gorm:"type:jsonb;not null;default:'{}';comment:页面模块草稿数据"`
}

func (SiteProject) TableName() string {
	return "sourcebuild-geo-site-project"
}
