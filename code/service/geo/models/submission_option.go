package models

import (
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
)

type SubmissionOption struct {
	fit.Model
	Type   bizstatus.SubmissionType `json:"type,omitempty" gorm:"type:smallint;not null;index;comment:维度 1行业领域 2综合门户 3所在地区 4入口级别 5收录情况 6链接类型 7发稿速度 8特殊行业 9高级选项 10价格排序"`
	Name   string                   `json:"name,omitempty" gorm:"type:varchar(50);not null;comment:选项名 如 IT科技/腾讯网/北京"`
	Sort   int                      `json:"sort,omitempty" gorm:"type:integer;default:0;comment:排序,值小靠前"`
	Status int                      `json:"status,omitempty" gorm:"type:smallint;default:1;comment:状态 0:禁用 1:启用"`
}

func (SubmissionOption) TableName() string {
	return "sourcebuild-geo-submission-option"
}
