package seodiagnose

import "sourcebuild.cn/code/microservices/internal/types"

type CreateTaskRequest struct {
	Website     string   `json:"website" form:"website" validate:"required,max=2048"`
	BrandName   string   `json:"brand_name" form:"brand_name" validate:"required,max=100"`
	Keywords    []string `json:"keywords" form:"keywords" validate:"required,min=1,max=20,dive,required,max=100"`
	Engine      string   `json:"engine" form:"engine" validate:"required,oneof=baidu bing"`
	ResultLimit int      `json:"result_limit" form:"result_limit" validate:"omitempty,oneof=10 20 30 50"`
	TrackedURLs []string `json:"tracked_urls" form:"tracked_urls" validate:"max=20,dive,required,max=2048"`
}

type ListTaskRequest struct {
	types.PageRequest
	OwnOnly bool `form:"own_only" json:"own_only"`
}
