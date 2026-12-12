package types

type ReportUpdateNotificationReadRequest struct {
	CustomerID string `form:"customer_id" json:"customer_id" validate:"required,max=64"`
	DeliveryID string `form:"delivery_id" json:"delivery_id" validate:"required,len=32,hexadecimal"`
	ReadToken  string `form:"read_token" json:"read_token" validate:"required,len=64,hexadecimal"`
}
