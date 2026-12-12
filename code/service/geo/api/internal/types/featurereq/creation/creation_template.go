package creation

import "sourcebuild.cn/code/microservices/internal/types"

type CreateCreationTemplateRequest struct {
	Name    string `json:"name" validate:"required,max=100"`
	Type    int    `json:"type" validate:"oneof=0 1"`
	Content string `json:"content" validate:"required,max=1500"`
}

type EditCreationTemplateRequest struct {
	Name    string `json:"name" validate:"required,max=100"`
	Type    int    `json:"type" validate:"oneof=0 1"`
	Content string `json:"content" validate:"required,max=1500"`
}

type QueryCreationTemplateListRequest struct {
	types.PageRequest
	Type *int   `form:"type" json:"type" validate:"omitempty,oneof=0 1"`
	Name string `form:"name" json:"name" validate:"omitempty,max=100"`
}

type DeleteCreationTemplateBatchRequest struct {
	IDs []uint `json:"ids" validate:"required,min=1,max=100"`
}
