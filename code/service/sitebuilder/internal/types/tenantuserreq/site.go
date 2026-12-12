package tenantuserreq

import (
	"encoding/json"
	"sourcebuild.cn/code/microservices/internal/types"
)

type CreateSiteProjectRequest struct {
	Name              string          `json:"name" validate:"required,max=100"`
	Slug              string          `json:"slug" validate:"required,max=100"`
	SiteType          string          `json:"site_type" validate:"required,oneof=company product solution"`
	TemplateCode      string          `json:"template_code" validate:"max=64"`
	KnowledgeBaseID   *uint           `json:"knowledge_base_id"`
	LogoText          string          `json:"logo_text" validate:"max=60"`
	LogoImageKey      string          `json:"logo_image_key" validate:"max=255"`
	FaviconKey        string          `json:"favicon_key" validate:"max=255"`
	SeoTitle          string          `json:"seo_title" validate:"max=100"`
	SeoDescription    string          `json:"seo_description" validate:"max=255"`
	ContactButtonText string          `json:"contact_button_text" validate:"max=30"`
	PrimaryColor      string          `json:"primary_color" validate:"max=16"`
	VisualStyle       string          `json:"visual_style" validate:"max=64"`
	DraftData         any             `json:"draft_data"`
	DynamicData       json.RawMessage `json:"dynamic_data" validate:"max=262144"`
}

type UpdateSiteProjectRequest struct {
	Name              string          `json:"name" validate:"required,max=100"`
	SiteType          string          `json:"site_type" validate:"required,oneof=company product solution"`
	TemplateCode      string          `json:"template_code" validate:"max=64"`
	LogoText          string          `json:"logo_text" validate:"max=60"`
	LogoImageKey      string          `json:"logo_image_key" validate:"max=255"`
	FaviconKey        string          `json:"favicon_key" validate:"max=255"`
	SeoTitle          string          `json:"seo_title" validate:"max=100"`
	SeoDescription    string          `json:"seo_description" validate:"max=255"`
	ContactButtonText string          `json:"contact_button_text" validate:"max=30"`
	PrimaryColor      string          `json:"primary_color" validate:"max=16"`
	VisualStyle       string          `json:"visual_style" validate:"max=64"`
	DraftData         any             `json:"draft_data"`
	DynamicData       json.RawMessage `json:"dynamic_data" validate:"max=262144"`
}

type CreateSiteBuildRequest struct {
	KnowledgeBaseID       *uint  `json:"knowledge_base_id"`
	RequestedInstructions string `json:"requested_instructions" validate:"max=2000"`
}

type PublishSiteProjectRequest struct {
	RevisionID uint `json:"revision_id" validate:"required,gt=0"`
}

type QuerySiteProjectListRequest struct {
	Name string `form:"name" validate:"max=100"`
	types.PageRequest
}
