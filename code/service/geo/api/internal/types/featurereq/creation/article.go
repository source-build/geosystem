package creation

import "sourcebuild.cn/code/microservices/internal/types"

type CreateArticleRequest struct {
	Title          string   `json:"title" validate:"required,max=255"`
	Content        string   `json:"content" validate:"required"`
	ArticleClassID uint     `json:"article_class_id" validate:"required"`
	KeywordID      uint     `json:"keyword_id" validate:"required"`
	BrandKeywords  string   `json:"brand_keywords" validate:"required,max=100"`
	ImageKeys      []string `json:"image_keys" validate:"omitempty"`
}

type EditArticleRequest struct {
	Title          string   `json:"title" validate:"required,max=255"`
	Content        string   `json:"content" validate:"required"`
	ArticleClassID uint     `json:"article_class_id" validate:"required"`
	KeywordID      uint     `json:"keyword_id" validate:"required"`
	BrandKeywords  string   `json:"brand_keywords" validate:"required,max=100"`
	ImageKeys      []string `json:"image_keys" validate:"omitempty"`
}

type QueryArticleListRequest struct {
	types.PageRequest
	Title          string `form:"title" json:"title" validate:"omitempty,max=255"`
	ArticleClassID *uint  `form:"article_class_id" json:"article_class_id" validate:"omitempty"`
	Source         *int   `form:"source" json:"source" validate:"omitempty,oneof=0 1"`
	TaskID         *uint  `form:"task_id" json:"task_id" validate:"omitempty"`
}
