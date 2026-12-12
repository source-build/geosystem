package types

type CommonPrivacyPolicyRequest struct {
	Id      uint   `json:"id"`
	Version string `json:"version"`
	Title   string `json:"title" validate:"required,max=255"`
	Key     string `json:"key" validate:"required,max=32"`
	Content string `json:"content" validate:"required"`
}

type UpdatePrivacyPolicyStatusRequest struct {
	Id     uint  `json:"id" validate:"required"`
	Status uint8 `json:"status" validate:"required,oneof=1 2 3"`
}
