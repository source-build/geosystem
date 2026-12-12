package models

import "github.com/source-build/go-fit"

type ResourceMapping struct {
	fit.Model
	Number    uint   `json:"number,omitempty" gorm:"type:int;not null;comment:排序"`
	Type      int8   `json:"type,omitempty" gorm:"type:tinyint;not null;comment:类型 1:模块(目录) 2:资源"`
	ParentId  uint   `json:"parent_id,omitempty" gorm:"type:bigint;not null;comment:上级ID"`
	Name      string `json:"name,omitempty" gorm:"type:varchar(128);not null;comment:资源名称(英文/首字母大写/驼峰命名) 需保证唯一"`
	Path      string `json:"path,omitempty" gorm:"type:varchar(512);not null;comment:资源路径"`
	Method    string `json:"method,omitempty" gorm:"type:varchar(255);comment:请求方法(GET/POST/PUT/DELETE等)"`
	RiskLevel int8   `json:"risk_level,omitempty" gorm:"type:tinyint;not null;default:0;comment:风险等级 0:无 1:高风险"`
	Describe  string `json:"describe,omitempty" gorm:"type:varchar(255);not null;comment:描述"`
	Status    int8   `json:"status,omitempty" gorm:"type:tinyint;default:1;not null;comment:状态 1:启用 2:禁用"`
}

func (ResourceMapping) TableName() string {
	return "sourcebuild-geo-resource-mapping"
}
