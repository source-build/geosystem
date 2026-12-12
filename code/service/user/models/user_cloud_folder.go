package models

import "github.com/source-build/go-fit"

type UserCloudFolder struct {
	fit.Model
	TenantId string `json:"tenant_id,omitempty" gorm:"type:varchar(6);index:idx_user_parent,priority:1;comment:租户id"`
	UserId   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;index:idx_user_parent,priority:2;comment:用户id"`
	ParentId uint   `json:"parent_id" gorm:"type:bigint;not null;default:0;index:idx_user_parent,priority:3;comment:上级id"`
	Key      string `json:"key,omitempty" gorm:"type:varchar(128);comment:对应对象存储中该级别的目录名称"`
	Label    string `json:"label,omitempty" gorm:"type:varchar(64);comment:文件夹名称"`
	Sort     int    `json:"sort" gorm:"type:int;not null;comment:排序"`
}

func (UserCloudFolder) TableName() string {
	return "sourcebuild-geo-user-cloud-folder"
}
