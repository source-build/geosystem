package models

import "github.com/source-build/go-fit"

type City struct {
	fit.Model
	Name         string `json:"name" gorm:"type:varchar(32);not null;comment:城市名称"`
	Abbreviation string `json:"abbreviation" gorm:"type:varchar(32);not null;comment:城市简称"`
	FullName     string `json:"full_name" gorm:"type:varchar(128);not null;comment:城市全称"`
	Pinyin       string `json:"pinyin" gorm:"type:varchar(128);not null;comment:城市拼音"`
	Code         int64  `json:"code" gorm:"type:bigint;comment:行政代码"`
	VoteCount    int64  `json:"vote_count" gorm:"type:bigint;comment:投票数量"`
	Status       int8   `json:"status" gorm:"type:tinyint;not null;comment:状态 1:已开通 2:未开通"`
	Default      int8   `json:"default" gorm:"type:tinyint;comment:是否为默认城市 1:默认城市"`
}

func (City) TableName() string {
	return "sourcebuild-geo-city"
}
