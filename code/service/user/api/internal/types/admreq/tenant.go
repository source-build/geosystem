package admreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
)

type CommonTenantRequest struct {
	AdminUserName   string `json:"admin_user_name" validate:"max=16"`
	AdminPassword   string `json:"admin_password" validate:"max=16"`
	TenantId        string `json:"tenant_id" validate:"required,max=6"`
	TenantName      string `json:"tenant_name" validate:"required,max=64"`
	ContactUserName string `json:"contact_user_name" validate:"required,max=16"`
	ContactPhone    string `json:"contact_phone" validate:"required,max=11"`
	CompanyName     string `json:"company_name" validate:"required,max=64"`
	LicenseNumber   string `json:"license_number" validate:"max=64"`
	Address         string `json:"address" validate:"max=128"`
	AccountCount    int    `json:"account_count" validate:"min=0"`
	Domain          string `json:"domain" validate:"max=255"`
	Remark          string `json:"remark" validate:"max=255"`
	Status          int8   `json:"status" validate:"oneof=0 1 2"`
	ExpireTime      string `json:"expire_time"`
}

type QueryTenantListRequest struct {
	types.PageRequest
	TenantId        string `form:"tenant_id" validate:"max=6"`
	TenantName      string `form:"tenant_name" validate:"max=64"`
	ContactUserName string `form:"contact_user_name" validate:"max=16"`
	ContactPhone    string `form:"contact_phone" validate:"max=11"`
	CompanyName     string `form:"company_name" validate:"max=64"`
}
