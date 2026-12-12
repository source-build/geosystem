package admreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
)

type BatchUserInfoRequest struct {
	Ids string `form:"ids" validate:"required"`
}

type SearchUserRequest struct {
	types.PageRequest
	Account string `form:"account" validate:"max=50"`
}

type QueryUserListRequest struct {
	types.PageRequest
	NickName     string `form:"nick_name" validate:"max=20"`
	Phone        string `form:"phone" validate:"max=16"`
	PlatformID   string `form:"platform_id" validate:"max=22"`
	TenantId     string `form:"tenant_id" validate:"max=6"`
	Status       int8   `form:"status" validate:"oneof=-1 0 1 2 3"`
	Gender       int    `form:"gender" validate:"oneof=0 1 2"`
	PlatformType uint8  `form:"platform_type" validate:"omitempty,oneof=1 2 3"`
}

type GetUserStatusCountRequest struct {
	NickName     string `form:"nick_name" validate:"max=20"`
	Phone        string `form:"phone" validate:"max=16"`
	PlatformID   string `form:"platform_id" validate:"max=22"`
	TenantId     string `form:"tenant_id" validate:"max=6"`
	Status       int8   `form:"status" validate:"oneof=-1 0 1 2 3"`
	Gender       int    `form:"gender" validate:"oneof=0 1 2"`
	PlatformType uint8  `form:"platform_type" validate:"omitempty,oneof=1 2 3"`
}

type QueryLoginRecordListRequest struct {
	types.PageRequest
	UserID      uint   `form:"user_id"`
	NickName    string `form:"nick_name" validate:"max=20"`
	PlatformID  string `form:"platform_id" validate:"max=22"`
	TenantId    string `form:"tenant_id" validate:"max=6"`
	LoginMethod string `form:"login_method" validate:"omitempty,max=16"`
	DeviceType  string `form:"device_type" validate:"omitempty,max=32"`
	StartTime   string `form:"start_time" validate:"omitempty,datetime=2006-01-02 15:04:05"`
	EndTime     string `form:"end_time" validate:"omitempty,datetime=2006-01-02 15:04:05"`
}
