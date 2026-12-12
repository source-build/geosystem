package models

import (
	"github.com/source-build/go-fit"
)

type SystemMenu struct {
	fit.Model
	Number       uint16 `json:"number,omitempty" gorm:"type:int(1);not null;comment:排序"`
	Name         string `json:"name,omitempty" gorm:"type:varchar(64);not null;comment:名称"`
	ShortName    string `json:"short_name,omitempty" gorm:"type:varchar(64);comment:简称"`
	Addr         string `json:"addr,omitempty" gorm:"type:varchar(64);not null;comment:路由地址"`
	RouteName    string `json:"route_name,omitempty" gorm:"type:varchar(100);comment:路由名称"`
	Path         string `json:"path,omitempty" gorm:"type:varchar(100);comment:组件路径"`
	IconType     uint8  `json:"icon_type" gorm:"type:tinyint;not null;comment:图标类型 0:无图标 1:本地图标 2:iconfont图标"`
	Icon         string `json:"icon,omitempty" gorm:"type:varchar(512);comment:图标"`
	Type         uint8  `json:"type,omitempty" gorm:"type:tinyint;not null;comment:类型 1:目录 2:菜单 3:按钮权限"`
	Show         uint8  `json:"show,omitempty" gorm:"type:tinyint;not null;default:1;comment:是否显示 1:显示 2:隐藏"`
	Cache        uint8  `json:"cache,omitempty" gorm:"type:tinyint;not null;default:1;comment:是否缓存 1:缓存 2:不缓存"`
	Status       uint8  `json:"status,omitempty" gorm:"type:tinyint;not null;default:1;comment:状态 1:启用 2:禁用"`
	ParentId     uint   `json:"parent_id" gorm:"type:bigint;not null;comment:父级id"`
	ResourceName string `json:"resource_name,omitempty" gorm:"type:varchar(128);comment:资源名称(关联resource_mapping)"`
	Describe     string `json:"describe,omitempty" gorm:"type:varchar(128);comment:描述"`
}

func (SystemMenu) TableName() string {
	return "sourcebuild-geo-system-menu"
}
