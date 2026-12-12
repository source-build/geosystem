package models

import "gorm.io/gorm"

type ApiResource struct {
	gorm.Model
	Mode     uint8  `json:"mode" gorm:"type:tinyint;not null;not null;comment:类型 1-资源 2-目录"`
	ParentId uint   `json:"parent_id" gorm:"type:bigint;not null;comment:父级id"`
	Resource string `json:"resource" gorm:"type:varchar(255);unique;not null;comment:资源"`
	Describe string `json:"describe" gorm:"type:varchar(255);comment:描述"`
	Method   string `json:"method" gorm:"type:varchar(255);comment:请求方法(GET,POST等)"`
	Type     uint8  `json:"type" gorm:"type:tinyint;not null;not null;comment:类型 1-私有 2-公开"`
}

func (ApiResource) TableName() string { return "sourcebuild-geo-api-resources" }
