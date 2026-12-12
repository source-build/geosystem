package models

import (
	"github.com/source-build/go-fit"
)

type Dept struct {
	fit.Model
	Number         uint16 `json:"number,omitempty" gorm:"type:int(1);not null;comment:排序"`
	TenantId       string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;comment:租户id"`
	DeptName       string `json:"dept_name,omitempty" gorm:"type:varchar(32);not null;comment:部门名称"`
	DeptNumber     string `json:"dept_number,omitempty" gorm:"type:varchar(16);comment:部门编号"`
	Tel            string `json:"tel,omitempty" gorm:"type:varchar(22);comment:联系电话"`
	PersonChargeId uint   `json:"person_charge_id,omitempty" gorm:"type:bigint;comment:部门负责人id"`
	ParentId       uint   `json:"parent_id" gorm:"type:bigint;comment:上级部门"`
	Status         uint8  `json:"status,omitempty" gorm:"type:tinyint;not null;comment:状态 1:正常 2:停用"`
}

func (Dept) TableName() string {
	return "sourcebuild-geo-dept"
}

type DeptMember struct {
	fit.Model
	DeptId uint `json:"dept_id" gorm:"type:bigint;comment:部门ID"`
	Dept   Dept `json:"-" gorm:"foreignKey:DeptId"`

	TenantId string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;comment:租户id"`
	Name     string `json:"name,omitempty" gorm:"type:varchar(16);not null;comment:姓名"`
	IdCard   string `json:"id_card,omitempty" gorm:"type:varchar(18);comment:身份证号"`
	Number   string `json:"number,omitempty" gorm:"type:varchar(128);comment:成员工号"`
	UserId   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:所属用户Id"`
	Phone    string `json:"phone,omitempty" gorm:"type:varchar(11);comment:登录手机号"`
}

func (DeptMember) TableName() string {
	return "sourcebuild-geo-dept-member"
}
