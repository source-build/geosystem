package creation

import "sourcebuild.cn/code/microservices/internal/types"

type CreateArticleClassRequest struct {
	Name string `json:"name" validate:"required,max=100"`
}

type EditArticleClassRequest struct {
	Name string `json:"name" validate:"required,max=100"`
}

type QueryArticleClassListRequest struct {
	types.PageRequest
	Name string `form:"name" json:"name" validate:"omitempty,max=100"`
}
