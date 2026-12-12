package material

type AIDistillationExtensionRequest struct {
	Keyword   string `json:"keyword" validate:"required,max=255"`
	BrandName string `json:"brand_name" validate:"required,max=255"`
}
