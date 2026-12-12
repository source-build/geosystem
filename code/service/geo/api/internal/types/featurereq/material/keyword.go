package material

import "sourcebuild.cn/code/microservices/internal/types"

type CreateKeywordRequest struct {
	MainKeyword string   `json:"main_keyword" validate:"required,max=128"`
	BrandName   string   `json:"brand_name" validate:"required,max=255"`
	Topics      []string `json:"topics" validate:"required,min=1,max=2000"`
}

type EditKeywordRequest struct {
	MainKeyword string `json:"main_keyword" validate:"required,max=128"`
	BrandName   string `json:"brand_name" validate:"required,max=255"`
}

type QueryKeywordListRequest struct {
	types.PageRequest
	MainKeyword string `form:"main_keyword" json:"main_keyword" validate:"omitempty,max=128"`
	Status      *int   `form:"status" json:"status" validate:"omitempty,oneof=0 1"`
}

type UpdateKeywordStatusRequest struct {
	Status int `json:"status" validate:"oneof=0 1"`
}
