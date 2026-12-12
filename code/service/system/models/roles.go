package models

import (
	"github.com/source-build/go-fit"
)

type SystemRole struct {
	fit.Model
	Number   uint   `json:"number,omitempty" gorm:"type:int;not null;comment:排序"`
	Type     uint8  `json:"type,omitempty" gorm:"type:tinyint;not null;comment:类型 1:角色 2:角色组"`
	ParentId uint   `json:"parent_id,omitempty" gorm:"type:bigint;not null;comment:上级ID"`
	Label    string `json:"label,omitempty" gorm:"type:varchar(128);not null;comment:角色名称"`
	Alias    string `json:"alias,omitempty" gorm:"type:varchar(128);unique;not null;comment:权限字符名称"`
	Describe string `json:"describe,omitempty" gorm:"type:varchar(255);not null;comment:角色描述"`
	Status   uint8  `json:"status,omitempty" gorm:"type:tinyint;default:1;not null;comment:状态 1:启用 2:禁用"`
	RoleType uint8  `json:"role_type,omitempty" gorm:"type:tinyint;default:1;not null;comment:角色类型 1:普通角色"`
}

func (SystemRole) TableName() string {
	return "sourcebuild-geo-system-role"
}
