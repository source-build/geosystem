package models

import "github.com/source-build/go-fit"

type SiteBuildPage struct {
	fit.Model
	BuildID uint   `json:"-" gorm:"type:bigint;not null;uniqueIndex:idx_site_build_page;index;comment:构建任务ID"`
	PageID  string `json:"page_id" gorm:"type:varchar(128);not null;uniqueIndex:idx_site_build_page;comment:页面标识"`
	State   string `json:"state" gorm:"type:varchar(32);not null;default:'pending';comment:页面阶段 pending待处理 calling调用中 response_saved已响应 validated已验证 expired已过期"`
	Calls   int    `json:"calls" gorm:"type:integer;not null;default:0;comment:模型逻辑调用次数"`
	Payload string `json:"-" gorm:"type:jsonb;not null;default:'{}';comment:生成候选响应与用量检查点"`
}

func (SiteBuildPage) TableName() string { return "sourcebuild-geo-site-build-page" }
