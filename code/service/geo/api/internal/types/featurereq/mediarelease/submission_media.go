package mediarelease

import "sourcebuild.cn/code/microservices/internal/types"

type QuerySubmissionMediaListRequest struct {
	types.PageRequest
	Name              string `form:"name" json:"name" validate:"omitempty,max=100"`
	IndustryOptionID  uint   `form:"industry_option_id" json:"industry_option_id" validate:"omitempty"`
	PortalOptionID    uint   `form:"portal_option_id" json:"portal_option_id" validate:"omitempty"`
	RegionOptionID    uint   `form:"region_option_id" json:"region_option_id" validate:"omitempty"`
	InclusionOptionID uint   `form:"inclusion_option_id" json:"inclusion_option_id" validate:"omitempty"`
	LinkOptionID      uint   `form:"link_option_id" json:"link_option_id" validate:"omitempty"`
	SpeedOptionID     uint   `form:"speed_option_id" json:"speed_option_id" validate:"omitempty"`
	SpecialOptionID   uint   `form:"special_option_id" json:"special_option_id" validate:"omitempty"`
}

type SubmitSubmissionMediaRequest struct {
	ArticleIDs []uint `json:"article_ids" validate:"required,min=1,dive,required"`
	MediaID    uint   `json:"media_id" validate:"required"`
}
