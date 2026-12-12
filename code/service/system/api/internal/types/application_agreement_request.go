package types

type CreateApplicationAgreementRequest struct {
	Name    string `json:"name" validate:"required,max=128"`
	Key     string `json:"key" validate:"required,max=128"`
	Content string `json:"content" validate:"required"`
}

type UpdateApplicationAgreementRequest struct {
	ID      uint   `json:"id" validate:"required,min=1"`
	Name    string `json:"name" validate:"max=128"`
	Key     string `json:"key" validate:"max=128"`
	Content string `json:"content" validate:"required"`
}
