package tenantreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateTenantUserRequest struct {
	NickName     string `json:"nick_name" validate:"max=16"`
	Account      string `json:"account" validate:"required,min=11,max=16"`
	InitPassword string `json:"init_password" validate:"required,min=8,max=16"`
	Exp          int64  `json:"exp,omitempty" validate:"gte=0"`
}

type EditTenantUserRequest struct {
	NickName     string `json:"nick_name" validate:"max=16"`
	Account      string `json:"account" validate:"omitempty,min=11,max=16"`
	InitPassword string `json:"init_password" validate:"omitempty,min=8,max=16"`
	Exp          int64  `json:"exp" validate:"gte=-1"`
}

type QueryTenantUserListRequest struct {
	types.PageRequest
	NickName   string `form:"nick_name" validate:"max=16"`
	Account    string `form:"account" validate:"max=16"`
	PlatformID string `form:"platform_id" validate:"max=22"`
	Status     int8   `form:"status"`
}

type BanTenantUserRequest struct {
	UserId      uint   `form:"user_id" json:"user_id" validate:"required"`
	Grade       string `form:"grade" json:"grade" validate:"required,oneof=TEMP FOREVER"`
	Describe    string `form:"describe" json:"describe" validate:"max=255"`
	ReleaseTime string `form:"release_time" json:"release_time" validate:"max=32"`
}

type UnbanTenantUserRequest struct {
	UserId uint `form:"user_id" json:"user_id" validate:"required"`
}

type ForceLogoutTenantUserRequest struct {
	UserId uint `form:"user_id" json:"user_id" validate:"required"`
}

type QueryTenantUserAccountListRequest struct {
	types.PageRequest
	NickName string `form:"nick_name" validate:"max=16"`
}

type QueryTenantUserAccountRecordListRequest struct {
	types.PageRequest
	UserId  uint   `form:"user_id" validate:"required"`
	BizType string `form:"biz_type" validate:"max=20"`
	Type    string `form:"type" validate:"max=32"`
}

type RechargeTenantUserAccountRequest struct {
	UserId  uint    `form:"user_id" json:"user_id" validate:"required"`
	Amount  float64 `form:"amount" json:"amount" validate:"required,gt=0"`
	Remarks string  `form:"remarks" json:"remarks" validate:"max=128"`
}
