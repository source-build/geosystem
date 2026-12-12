package devicereq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateDeviceRequest struct {
	Name string `json:"name" validate:"required,max=32"`
}

type UpdateDeviceRequest struct {
	Name *string `json:"name" validate:"omitempty,max=32"`
}

type BindDeviceRequest struct {
	TenantId string `json:"tenant_id" validate:"omitempty,max=6"`
	UserId   uint   `json:"user_id" validate:"omitempty"`
}

type ListDeviceRequest struct {
	types.PageRequest
	Name       string `form:"name" validate:"omitempty,max=32"`
	Status     *uint8 `form:"status" validate:"omitempty,oneof=0 1"`
	DeviceType string `form:"device_type" validate:"omitempty,oneof=1 2"`
}

type WSDeviceConnectRequest struct {
	DeviceCode  string `form:"device_code" validate:"required,max=32"`
	MachineCode string `form:"machine_code" validate:"required,max=128"`
}

type GetDeviceAIWindowCountRequest struct {
	DeviceCode string `form:"device_code" validate:"required,max=32"`
}

type GetWindowListRequest struct {
	DeviceCode string `form:"device_code" validate:"required,max=32"`
}

type CreateWindowRequest struct {
	Type       string `json:"type" validate:"required,oneof=ai articlePush"`
	Name       string `json:"name" validate:"required,max=32"`
	Ais        string `json:"ais" validate:"required_if=Type ai,max=256"`
	Persistent bool   `json:"persistent"`
}

type GetWindowDetailRequest struct {
	WindowID string `json:"window_id" validate:"required,max=32"`
}

type SetWindowSpecialDiagnosisRequest struct {
	WindowID string `form:"window_id" json:"window_id" validate:"required,max=128"`
	Enabled  *bool  `form:"enabled" json:"enabled" validate:"required"`
}

type SetWindowProxyRequest struct {
	WindowID string `json:"window_id" validate:"required,max=128"`
	Proxy    string `json:"proxy" validate:"max=200"`
	Username string `json:"username" validate:"max=128"`
	Password string `json:"password" validate:"max=128"`
}

type RestartWindowRequest struct {
	WindowID string `json:"window_id" validate:"required,max=128"`
	Force    bool   `json:"force"`
}

type DeleteWindowRequest struct {
	DeviceID uint   `uri:"id" binding:"required"`
	WindowID string `uri:"window_id" binding:"required,max=128"`
}

type RestartAppRequest struct {
	Force bool `json:"force"`
}
