package loginreq

import (
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type DeviceRequest struct {
	EnvType    biztype.UserLoginEnvType `json:"env_type" validate:"required,oneof=MOBILE WEB H5 WX_H5 WX_MP ALIPAY_MP"`
	DeviceId   string                   `json:"device_id" validate:"required,min=1,max=128"`
	DeviceName string                   `json:"device_name" validate:"required,min=1,max=100"`
}

type AdmLoginRequest struct {
	Identifier   string `json:"identifier" validate:"required,max=50"`
	Pwd          string `json:"pwd"  validate:"required,max=512"`
	CaptchaToken string `json:"captcha_token" validate:"max=128"`
	DeviceRequest
}

type TenantLoginRequest struct {
	Identifier   string `json:"identifier" validate:"required,max=50"`
	Pwd          string `json:"pwd"  validate:"required,max=512"`
	TenantId     string `json:"tenant_id" validate:"required,max=6"`
	CaptchaToken string `json:"captcha_token" validate:"max=128"`
	DeviceRequest
}

type TenantWxQrCodeLoginRequest struct {
	DeviceRequest
}

type UserWxMpLoginRequest struct {
	PhoneNumberCode string `json:"phone_number_code" validate:"max=512"`
	Code            string `json:"code" validate:"required,max=512"`
	DeviceRequest
}

type UserAlipayMpLoginRequest struct {
	Sign string `json:"sign" validate:"required,max=9999"`
	Code string `json:"code" validate:"required,max=512"`
	DeviceRequest
}
