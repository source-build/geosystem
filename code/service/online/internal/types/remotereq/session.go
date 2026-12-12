package remotereq

type CreateSessionRequest struct {
	DeviceID uint `json:"device_id" form:"device_id" validate:"required"`
}
