package models

import "github.com/source-build/go-fit"

type SiteTemplateAsset struct {
	fit.Model
	TemplateID    uint   `json:"template_id" gorm:"type:bigint;not null;index:idx_site_template_asset_template_role_sort,priority:1;comment:模板ID"`
	TenantID      string `json:"-" gorm:"type:varchar(6);not null;comment:发布租户ID"`
	CreatorUserID uint   `json:"-" gorm:"type:bigint;not null;comment:素材所属用户ID"`
	Role          string `json:"role" gorm:"type:varchar(16);not null;index:idx_site_template_asset_template_role_sort,priority:2;comment:素材角色 cover封面 screenshot效果图"`
	Sort          int    `json:"sort" gorm:"type:integer;not null;default:0;index:idx_site_template_asset_template_role_sort,priority:3;comment:效果图顺序"`
	StorageKey    string `json:"-" gorm:"type:varchar(512);not null;comment:云图片对象键"`
	MimeType      string `json:"mime_type" gorm:"type:varchar(64);not null;comment:真实图片类型"`
	Size          int64  `json:"size" gorm:"type:bigint;not null;default:0;comment:图片字节数"`
}

func (SiteTemplateAsset) TableName() string { return "sourcebuild-geo-site-template-asset" }
