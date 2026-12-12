package types

type SaveConfigRequest struct {
	Key    string                 `json:"key" validate:"required,min=1"`
	Config map[string]interface{} `json:"config" validate:"required"`
}
