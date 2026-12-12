package tenantreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateAccountPasswordRequest struct {
	SiteName string `form:"site_name" json:"site_name" validate:"required"`
	SiteURL  string `form:"site_url" json:"site_url" validate:"omitempty"`
	Account  string `form:"account" json:"account" validate:"required"`
	Password string `form:"password" json:"password" validate:"required"`
	Nickname string `form:"nickname" json:"nickname" validate:"omitempty"`
}

type EditAccountPasswordRequest struct {
	SiteName string `form:"site_name" json:"site_name" validate:"required"`
	SiteURL  string `form:"site_url" json:"site_url" validate:"omitempty"`
	Account  string `form:"account" json:"account" validate:"required"`
	Password string `form:"password" json:"password" validate:"required"`
	Nickname string `form:"nickname" json:"nickname" validate:"omitempty"`
}

type QueryAccountPasswordListRequest struct {
	types.PageRequest
	SiteName string `form:"site_name" json:"site_name" validate:"omitempty"`
	Account  string `form:"account" json:"account" validate:"omitempty"`
}
