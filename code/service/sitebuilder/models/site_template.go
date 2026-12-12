package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type SiteTemplate struct {
	fit.Model
	TenantID        string     `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;uniqueIndex:uk_site_template_request,priority:1;comment:发布租户ID"`
	CreatorUserID   uint       `json:"creator_user_id" gorm:"type:bigint;not null;index;uniqueIndex:uk_site_template_request,priority:2;comment:发布用户ID"`
	SourceProjectID uint       `json:"-" gorm:"type:bigint;not null;comment:来源项目ID"`
	Code            string     `json:"code" gorm:"type:varchar(64);not null;uniqueIndex;comment:模板编码"`
	Name            string     `json:"name" gorm:"type:varchar(100);not null;comment:模板名称"`
	Description     string     `json:"description" gorm:"type:varchar(1000);not null;default:'';comment:模板介绍"`
	Source          string     `json:"source" gorm:"type:varchar(16);not null;index;comment:来源 system系统 user用户"`
	SiteType        string     `json:"site_type" gorm:"type:varchar(32);not null;index;comment:站点类型 company企业 product产品 solution方案"`
	PrimaryColor    string     `json:"primary_color" gorm:"type:varchar(16);not null;default:'';comment:主题色"`
	VisualStyle     string     `json:"visual_style" gorm:"type:varchar(64);not null;default:'';comment:视觉风格"`
	Snapshot        string     `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:独立结构风格快照"`
	CoverAssetID    *uint      `json:"-" gorm:"type:bigint;comment:封面素材ID"`
	Status          string     `json:"status" gorm:"type:varchar(16);not null;default:'draft';index;comment:发布状态 draft草稿 published上架 offline下架"`
	ReviewStatus    string     `json:"review_status" gorm:"type:varchar(16);not null;default:'approved';index;comment:审核状态 pending待审核 approved通过 rejected拒绝"`
	ReviewReason    string     `json:"review_reason" gorm:"type:varchar(500);not null;default:'';comment:审核说明"`
	Version         int        `json:"version" gorm:"type:integer;not null;default:1;comment:编辑版本"`
	Sort            int        `json:"sort" gorm:"type:integer;not null;default:0;comment:排序权重"`
	PublishedAt     *time.Time `json:"published_at" gorm:"type:timestamptz;index;comment:上架时间"`
	RequestKey      string     `json:"-" gorm:"type:varchar(128);not null;uniqueIndex:uk_site_template_request,priority:3;comment:分享幂等键"`
	RequestHash     string     `json:"-" gorm:"type:varchar(64);not null;comment:分享请求摘要"`
}

func (SiteTemplate) TableName() string { return "sourcebuild-geo-site-template" }
