package models

import (
	"github.com/source-build/go-fit"
)

type Topics struct {
	fit.Model
	TenantID     string  `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID       uint    `json:"user_id,omitempty" gorm:"type:bigint;comment:用户id"`
	KeywordId    uint    `json:"keyword_id,omitempty" gorm:"type:bigint;not null;index:idx_keyword_status,priority:1;comment:关联关键词"`
	Keyword      Keyword `json:"-" gorm:"foreignKey:KeywordId"`
	Content      string  `json:"content,omitempty" gorm:"type:varchar(255);not null;comment:内容(问题)"`
	Status       int     `json:"status,omitempty" gorm:"type:smallint;not null;default:0;index:idx_keyword_status,priority:2;comment:状态 0:未使用 1:已使用"`
	Source       int     `json:"source,omitempty" gorm:"type:smallint;comment:来源 0:AI生成 1:手动"`
	RecordStatus int     `json:"record_status,omitempty" gorm:"type:smallint;not null;default:0;comment:收录状态 0:未收录 1:已收录"`
	UseCount     int     `json:"use_count,omitempty" gorm:"type:integer;not null;default:0;comment:使用次数"`
}

func (Topics) TableName() string {
	return "sourcebuild-geo-topics"
}
