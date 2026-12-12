package models

import "github.com/source-build/go-fit"

func (DocumentCenter) TableName() string {
	return "sourcebuild-geo-document-center"
}

type DocumentCenter struct {
	fit.Model
	ParentId uint   `json:"parent_id" gorm:"type:bigint;not null;comment:上级id"`
	IsDel    uint8  `json:"is_del,omitempty" gorm:"type:tinyint;comment:是否可删除 1:不可被删除"`
	Key      string `json:"key,omitempty" gorm:"type:varchar(128);comment:对应对象存储中该级别的目录名称"`
	Label    string `json:"label,omitempty" gorm:"type:varchar(64);comment:名称(中文名称)"`
	Sort     int    `json:"sort" gorm:"type:int;not null;comment:排序"`
}
