package models

import "time"

type SiteTemplateReaction struct {
	ID         uint      `json:"id" gorm:"primaryKey;type:bigint"`
	TemplateID uint      `json:"template_id" gorm:"type:bigint;not null;uniqueIndex:uk_site_template_reaction;comment:模板ID"`
	UserID     uint      `json:"user_id" gorm:"type:bigint;not null;uniqueIndex:uk_site_template_reaction;index;comment:用户ID"`
	TenantID   string    `json:"tenant_id" gorm:"type:varchar(6);not null;comment:操作租户ID"`
	Kind       string    `json:"kind" gorm:"type:varchar(16);not null;uniqueIndex:uk_site_template_reaction;comment:互动类型 like点赞 favorite收藏"`
	CreatedAt  time.Time `json:"created_at" gorm:"type:timestamptz;not null;comment:创建时间"`
}

func (SiteTemplateReaction) TableName() string { return "sourcebuild-geo-site-template-reaction" }
