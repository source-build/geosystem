package models

import "github.com/source-build/go-fit"

type CreationTemplate struct {
	fit.Model
	TenantID string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	Name     string `json:"name,omitempty" gorm:"type:varchar(100);comment:模板名称"`
	Type     int    `json:"type,omitempty" gorm:"type:smallint;not null;default:0;comment:模板类型 0:文章创作 1:标题创作"`
	Content  string `json:"content,omitempty" gorm:"type:varchar(1500);not null;comment:模板内容"`
}

func (CreationTemplate) TableName() string {
	return "sourcebuild-geo-creation-template"
}
