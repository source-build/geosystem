package tenantuserreq

import "sourcebuild.cn/code/microservices/internal/types"

type SaveSiteContentGroupRequest struct {
	ID        uint   `json:"id"`
	Name      string `json:"name" validate:"required,max=100"`
	SortOrder int    `json:"sort_order" validate:"min=0,max=100000"`
}

type SaveSiteCarouselItemRequest struct {
	ID        uint   `json:"id"`
	Title     string `json:"title" validate:"max=200"`
	MediaType string `json:"media_type" validate:"omitempty,oneof=image video"`
	ImageKey  string `json:"image_key" validate:"max=512"`
	VideoKey  string `json:"video_key" validate:"max=512"`
	LinkURL   string `json:"link_url" validate:"max=1024"`
	SortOrder int    `json:"sort_order" validate:"min=0,max=100000"`
	Enabled   bool   `json:"enabled"`
}

type SortSiteCarouselItemsRequest struct {
	BeforeIDs []uint `json:"before_ids" validate:"required,min=2,max=20,dive,gt=0"`
	AfterIDs  []uint `json:"after_ids" validate:"required,min=2,max=20,dive,gt=0"`
}

type SaveSiteArticleRequest struct {
	ID             uint   `json:"id"`
	CategoryID     uint   `json:"category_id" validate:"required,gt=0"`
	Title          string `json:"title" validate:"required,max=200"`
	Summary        string `json:"summary" validate:"max=1000"`
	CoverKey       string `json:"cover_key" validate:"max=512"`
	Markdown       string `json:"markdown" validate:"required,max=200000"`
	SeoTitle       string `json:"seo_title" validate:"max=200"`
	SeoDescription string `json:"seo_description" validate:"max=1000"`
}

type QuerySiteContentRequest struct {
	types.PageRequest
	Name       string `form:"name" validate:"max=200"`
	CategoryID uint   `form:"category_id"`
	Status     string `form:"status" validate:"omitempty,oneof=draft published offline"`
}
