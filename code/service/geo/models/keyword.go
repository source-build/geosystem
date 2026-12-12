package models

import (
	"github.com/source-build/go-fit"
)

type Keyword struct {
	fit.Model
	TenantID       string   `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID         uint     `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	UserPlatformID string   `json:"user_platform_id,omitempty" gorm:"type:varchar(22);comment:用户平台id"`
	MainKeyword    string   `json:"main_keyword,omitempty" gorm:"type:varchar(128);comment:主关键词"`
	BrandName      string   `json:"brand_name,omitempty" gorm:"type:varchar(255);comment:品牌名称/简称(达标命中信息)"`
	QuestionCount  int      `json:"question_count,omitempty" gorm:"type:integer;default:0;comment:问题数量"`
	Status         int      `json:"status,omitempty" gorm:"type:smallint;not null;default:0;comment:状态;0:启用 1:禁用"`
	Topics         []Topics `json:"-" gorm:"foreignKey:KeywordId;constraint:OnDelete:CASCADE"`
}

func (Keyword) TableName() string {
	return "sourcebuild-geo-keyword"
}
