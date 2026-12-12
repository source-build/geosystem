package models

import "github.com/source-build/go-fit"

type AccountPassword struct {
	fit.Model
	TenantID string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户id"`
	UserID   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;index;comment:添加人id"`
	SiteName string `json:"site_name,omitempty" gorm:"type:varchar(255);not null;comment:站点名称"`
	SiteURL  string `json:"site_url,omitempty" gorm:"type:varchar(500);comment:站点链接"`
	Account  string `json:"account,omitempty" gorm:"type:varchar(255);not null;comment:账号"`
	Password string `json:"password,omitempty" gorm:"type:varchar(255);not null;comment:密码"`
	Nickname string `json:"nickname,omitempty" gorm:"type:varchar(100);comment:昵称"`
}

func (AccountPassword) TableName() string {
	return "sourcebuild-geo-account-password"
}
