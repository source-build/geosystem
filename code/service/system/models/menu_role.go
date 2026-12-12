package models

import (
	"github.com/source-build/go-fit"
)

type SystemMenuRole struct {
	fit.Model
	MenuId uint `json:"menu_id" gorm:"type:bigint;not null;comment:菜单ID"`
	RoleId uint `json:"role_id" gorm:"type:bigint;comment:角色ID"`
}

func (SystemMenuRole) TableName() string {
	return "sourcebuild-geo-system-menu-role"
}
