package models

import (
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type User struct {
	fit.Model
	NickName   string `json:"nick_name,omitempty" gorm:"type:varchar(20);not null;comment:昵称"`
	Gender     int    `json:"gender,omitempty" gorm:"type:tinyint;default:0;not null;comment:性别 0:未知 1:女 2:男"`
	BirthYear  int    `json:"birth_year,omitempty" gorm:"type:int;comment:出生-年"`
	BirthMonth int    `json:"birth_month,omitempty" gorm:"type:int;comment:出生-月"`
	BirthDay   int    `json:"birth_day,omitempty" gorm:"type:int;comment:出生-日"`
	Province   string `json:"province,omitempty" gorm:"type:varchar(32);comment:地址-省"`
	City       string `json:"city,omitempty" gorm:"type:varchar(32);comment:地址-市"`
	Area       string `json:"area,omitempty" gorm:"type:varchar(32);comment:地址-区"`

	PlatformID string `json:"platform_id,omitempty" gorm:"type:varchar(22);comment:平台id"`

	TenantId string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;comment:租户id(6位数) 普通用户为空"`
	Avatar   string `json:"avatar,omitempty" gorm:"type:varchar(255);comment:头像"`

	Roles string `json:"roles,omitempty" gorm:"type:varchar(255);comment:角色(多个角色逗号分隔)"`

	Status         uint8      `json:"status" gorm:"type:tinyint;not null;default:0;comment:状态 0:启用 1:禁用(查禁用表) 2:用户已注销 3:锁定 4:账户未绑定任何部门成员"`
	Exp            int64      `json:"exp,omitempty" gorm:"type:bigint;comment:账号过期时间"`
	Identification uint8      `json:"identification,omitempty" gorm:"type:tinyint;not null;default:0;comment:实名认证 0:无 1:已实名"`
	LastLogin      *time.Time `json:"last_login,omitempty" gorm:"type:datetime;comment:最后登录时间"`
}

func (*User) TableName() string {
	return "sourcebuild-geo-user"
}

func (u *User) GetUserId() string {
	return strconv.Itoa(int(u.ID))
}

func (u *User) GetRoles() []string {
	if u.Roles == "" {
		return []string{}
	}

	roleArray := strings.Split(u.Roles, ",")
	var result []string
	for _, role := range roleArray {
		trimmedRole := strings.TrimSpace(role)
		if trimmedRole != "" {
			result = append(result, trimmedRole)
		}
	}
	return result
}

func (u *User) HasRole(role string) bool {
	if role == "" || u.Roles == "" {
		return false
	}

	roles := u.GetRoles()
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

func (u *User) HasAnyRole(roles ...string) bool {
	if len(roles) == 0 || u.Roles == "" {
		return false
	}

	userRolesMap := make(map[string]bool)
	for _, role := range u.GetRoles() {
		userRolesMap[role] = true
	}

	for _, role := range roles {
		trimmedRole := strings.TrimSpace(role)
		if trimmedRole != "" && userRolesMap[trimmedRole] {
			return true
		}
	}
	return false
}

func (u *User) HasAllRoles(roles ...string) bool {
	if len(roles) == 0 {
		return true
	}

	if u.Roles == "" {
		return false
	}

	userRolesMap := make(map[string]bool)
	for _, role := range u.GetRoles() {
		userRolesMap[role] = true
	}

	for _, role := range roles {
		trimmedRole := strings.TrimSpace(role)
		if trimmedRole != "" && !userRolesMap[trimmedRole] {
			return false
		}
	}
	return true
}

func (u *User) SetRoles(roles []string) {
	if len(roles) == 0 {
		u.Roles = ""
		return
	}

	roleMap := make(map[string]bool)
	var result []string
	for _, role := range roles {
		trimmedRole := strings.TrimSpace(role)
		if trimmedRole != "" && !roleMap[trimmedRole] {
			roleMap[trimmedRole] = true
			result = append(result, trimmedRole)
		}
	}

	u.Roles = strings.Join(result, ",")
}

func (u *User) AddRole(role string) {
	trimmedRole := strings.TrimSpace(role)
	if trimmedRole == "" {
		return
	}

	if u.HasRole(trimmedRole) {
		return
	}

	roles := u.GetRoles()
	roles = append(roles, trimmedRole)
	u.SetRoles(roles)
}

func (u *User) RemoveRole(role string) {
	trimmedRole := strings.TrimSpace(role)
	if trimmedRole == "" || u.Roles == "" {
		return
	}

	var newRoles []string
	for _, r := range u.GetRoles() {
		if r != trimmedRole {
			newRoles = append(newRoles, r)
		}
	}

	u.SetRoles(newRoles)
}

func (u *User) IsAdminUser() bool {
	return strings.HasPrefix(u.PlatformID, string(biztype.PlatformIDPrefixAdmin))
}
