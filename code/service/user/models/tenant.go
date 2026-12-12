package models

import (
	"strconv"
	"time"

	"github.com/source-build/go-fit"
)

type Tenant struct {
	fit.Model
	UserId          uint       `json:"user_id"`
	User            User       `json:"-" gorm:"foreignKey:UserId"`
	TenantId        string     `json:"tenant_id,omitempty" gorm:"type:varchar(6);unique;not null;comment:租户id(6位数)"`
	TenantName      string     `json:"tenant_name,omitempty" gorm:"type:varchar(64);not null;comment:租户名称"`
	ContactUserName string     `json:"contact_user_name,omitempty" gorm:"type:varchar(16);not null;comment:联系人"`
	ContactPhone    string     `json:"contact_phone,omitempty" gorm:"type:varchar(11);not null;comment:联系电话"`
	CompanyName     string     `json:"company_name,omitempty" gorm:"type:varchar(64);not null;comment:企业名称"`
	LicenseNumber   string     `json:"license_number,omitempty" gorm:"type:varchar(64);comment:企业统一社会信用代码"`
	Address         string     `json:"address,omitempty" gorm:"type:varchar(128);comment:企业地址"`
	AccountCount    int        `json:"account_count,omitempty" gorm:"type:smallint;not null;default:0;comment:限制账号数量"`
	Domain          string     `json:"domain,omitempty" gorm:"type:varchar(255);comment:域名绑定"`
	Remark          string     `json:"remark,omitempty" gorm:"type:varchar(255);comment:备注"`
	Status          int8       `json:"status" gorm:"type:tinyint;not null;default:0;comment:状态 0:启用 1:禁用 2:锁定(租户管理员无法登录,触发条件可能是密码输入错误次数过多) 3:租户已注销"`
	ExpireTime      *time.Time `json:"expire_time,omitempty" gorm:"type:datetime;comment:到期时间 为空表示永久有效"`
}

func (Tenant) TableName() string {
	return "sourcebuild-geo-tenant"
}

func (t Tenant) GetUserId() string {
	return strconv.Itoa(int(t.UserId))
}
