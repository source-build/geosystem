package tenantreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateSubmissionMediaRequest struct {
	MediaIDs []uint `json:"media_ids" validate:"required,min=1"`
}

type EditSubmissionMediaRequest struct {
	Power             float64 `json:"power" validate:"omitempty,min=0"`
	Remark            string  `json:"remark" validate:"omitempty,max=1000"`
	Sort              int     `json:"sort" validate:"omitempty"`
	CaseURL           string  `json:"case_url" validate:"omitempty,max=500"`
	SiteURL           string  `json:"site_url" validate:"omitempty,max=500"`
	SogouPCWeight     int     `json:"sogou_pc_weight" validate:"omitempty,min=0"`
	SogouMobileWeight int     `json:"sogou_mobile_weight" validate:"omitempty,min=0"`
	So360PCWeight     int     `json:"so360_pc_weight" validate:"omitempty,min=0"`
	So360MobileWeight int     `json:"so360_mobile_weight" validate:"omitempty,min=0"`
	BingWeight        int     `json:"bing_weight" validate:"omitempty,min=0"`
}

type BatchUpdateSubmissionMediaStatusRequest struct {
	IDs    []uint `json:"ids" validate:"required,min=1"`
	Status int    `json:"status" validate:"oneof=0 1"`
}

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
	Status            *int   `form:"status" json:"status" validate:"omitempty"`
}
