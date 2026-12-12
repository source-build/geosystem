package types

type MenuNumberRequest struct {
	Number uint16 `json:"number" form:"number" validate:"required,min=0,max=65535"`
}
