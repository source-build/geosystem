package models

import "github.com/source-build/go-fit"

type ArticleClass struct {
	fit.Model
	TenantID       string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID         uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	Name           string `json:"name,omitempty" gorm:"type:varchar(100);comment:分类名称"`
	ArticleCount   int16  `json:"article_count,omitempty" gorm:"type:smallint;default:0;comment:文章数量"`
	RemainingCount int16  `json:"remaining_count,omitempty" gorm:"type:smallint;default:-1;comment:剩余可创建文章数量 -1=不限制"`
}

func (ArticleClass) TableName() string {
	return "sourcebuild-geo-article-class"
}
