package tenantreq

import "sourcebuild.cn/code/microservices/internal/types"

type QueryDeptMemberListRequest struct {
	types.PageRequest
	Name   string `form:"name" validate:"max=16"`
	Phone  string `form:"phone" validate:"max=22"`
	DeptId uint   `form:"dept_id"`
}

type CommonDeptRequest struct {
	Number         uint16 `json:"number"`
	DeptName       string `json:"dept_name" validate:"required,max=32"`
	DeptNumber     string `json:"dept_number"`
	Tel            string `json:"tel" validate:"max=22"`
	PersonChargeId uint   `json:"person_charge_id"`
	ParentId       uint   `json:"parent_id"`
}

type CommonDeptMemberRequest struct {
	DeptId uint   `json:"dept_id" validate:"required"`
	Name   string `json:"name" validate:"required,max=16"`
	Number string `json:"number" validate:"max=128"`
	IdCard string `json:"id_card" validate:"max=18"`

	LoginPhone      string `json:"login_phone" validate:"max=50"`
	InitPassword    string `json:"init_password" validate:"max=32"`
	UserId          uint   `json:"user_id"`
	DefaultRoleName string `json:"default_role_name,omitempty" validate:"max=64"`
}

type GrantUserRoleRequest struct {
	UserId   uint   `json:"user_id" validate:"required"`
	RoleName string `json:"role_name" validate:"required,max=64"`
}

type RevokeUserRoleRequest struct {
	UserId   uint   `json:"user_id" validate:"required"`
	RoleName string `json:"role_name" validate:"required,max=64"`
}

type BanAccountRequest struct {
	UserId      uint   `json:"user_id" validate:"required"`
	Grade       string `json:"grade" validate:"required,oneof=TEMP FOREVER"`
	Describe    string `json:"describe" validate:"max=255"`
	ReleaseTime string `json:"release_time" validate:"max=32"`
}

type UnbanAccountRequest struct {
	UserId uint `json:"user_id" validate:"required"`
}
