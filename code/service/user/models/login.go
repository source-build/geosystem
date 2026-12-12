package models

type WxQrCodeAuthHash struct {
	UserId   uint   `json:"user_id" redis:"user_id"`
	TenantId string `json:"tenant_id" redis:"tenant_id"`
	Status   string `json:"status" redis:"status"`
}
