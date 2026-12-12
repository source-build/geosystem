package types

type VerifyUpdateNotificationConfigRequest struct {
	KeyID           string `form:"key_id" json:"key_id" binding:"required,max=64"`
	PublicKeyBase64 string `form:"public_key_base64" json:"public_key_base64" binding:"required"`
}
