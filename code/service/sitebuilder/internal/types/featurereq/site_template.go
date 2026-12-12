package featurereq

import "sourcebuild.cn/code/microservices/internal/types"

type QuerySiteTemplateRequest struct {
	types.PageRequest
	Name     string `form:"name" validate:"max=100"`
	SiteType string `form:"site_type" validate:"omitempty,oneof=company product solution"`
	Source   string `form:"source" validate:"omitempty,oneof=system user"`
}

type SaveSiteTemplateRequest struct {
	ProjectID      uint     `json:"project_id"`
	Name           string   `json:"name" validate:"required,max=100"`
	Description    string   `json:"description" validate:"max=1000"`
	Instructions   string   `json:"instructions" validate:"max=2000"`
	CoverKey       string   `json:"cover_key" validate:"max=512"`
	ScreenshotKeys []string `json:"screenshot_keys" validate:"max=5,dive,max=512"`
	Publish        bool     `json:"publish"`
	RequestKey     string   `json:"request_key" validate:"max=128"`
	Version        int      `json:"version"`
}

type SiteTemplateStatusRequest struct {
	Status  string `json:"status" validate:"required,oneof=published offline"`
	Version int    `json:"version" validate:"required,min=1"`
}

type UseSiteTemplateRequest struct {
	Name            string `json:"name" validate:"required,max=100"`
	Slug            string `json:"slug" validate:"required,max=100"`
	KnowledgeBaseID *uint  `json:"knowledge_base_id" validate:"required"`
	RequestKey      string `json:"request_key" validate:"required,max=128"`
}
