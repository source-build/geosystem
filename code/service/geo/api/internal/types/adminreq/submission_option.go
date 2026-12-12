package adminreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateSubmissionOptionRequest struct {
	Type int    `json:"type" validate:"required,oneof=1 2 3 4 5 6 7 8 9 10"`
	Name string `json:"name" validate:"required,max=50"`
	Sort int    `json:"sort" validate:"omitempty,min=0"`
}

type EditSubmissionOptionRequest struct {
	Type   int    `json:"type" validate:"required,oneof=1 2 3 4 5 6 7 8 9 10"`
	Name   string `json:"name" validate:"required,max=50"`
	Sort   int    `json:"sort" validate:"omitempty,min=0"`
	Status int    `json:"status" validate:"omitempty,oneof=0 1"`
}

type QuerySubmissionOptionListRequest struct {
	types.PageRequest
	Type   int    `form:"type" json:"type" validate:"omitempty,oneof=1 2 3 4 5 6 7 8 9 10"`
	Name   string `form:"name" json:"name" validate:"omitempty,max=50"`
	Status *int   `form:"status" json:"status" validate:"omitempty"`
}
