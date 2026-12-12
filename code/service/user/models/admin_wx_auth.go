package models

import (
	"github.com/source-build/go-fit"
)

type AdminWxAuth struct {
	fit.Model
	UserID   uint   `json:"user_id"`
	TenantId string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:所属租户id"`
	Openid   string `json:"openid,omitempty" gorm:"type:varchar(50);not null;comment:授权标识,微信openid"`
	Role     string `json:"role,omitempty" gorm:"type:varchar(16);not null;comment:角色"`
	Status   uint8  `json:"status,omitempty" gorm:"type:tinyint;not null;default:1;comment:状态"`
}

func (AdminWxAuth) TableName() string {
	return "sourcebuild-geo-admin-wx-auth"
}

type AdminWxAuthHash struct {
	UserId   uint   `json:"user_id" redis:"user_id"`
	TenantId string `json:"tenant_id" redis:"tenant_id"`
	Role     string `json:"role" redis:"role"`
}

type RootConfirmAdminWxAuthHash struct {
	ID     uint   `json:"id" redis:"id"`
	Openid string `json:"openid" redis:"openid"`
}
