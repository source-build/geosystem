package adminreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateSubmissionMediaRequest struct {
	Name              string  `json:"name" validate:"required,max=100"`
	LogoURL           string  `json:"logo_url" validate:"omitempty,max=500"`
	Remark            string  `json:"remark" validate:"omitempty,max=1000"`
	Sort              int     `json:"sort" validate:"omitempty"`
	CaseURL           string  `json:"case_url" validate:"omitempty,max=500"`
	SiteURL           string  `json:"site_url" validate:"omitempty,max=500"`
	SogouPCWeight     int     `json:"sogou_pc_weight" validate:"omitempty,min=0"`
	SogouMobileWeight int     `json:"sogou_mobile_weight" validate:"omitempty,min=0"`
	So360PCWeight     int     `json:"so360_pc_weight" validate:"omitempty,min=0"`
	So360MobileWeight int     `json:"so360_mobile_weight" validate:"omitempty,min=0"`
	BingWeight        int     `json:"bing_weight" validate:"omitempty,min=0"`
	IndustryOptionID  uint    `json:"industry_option_id" validate:"omitempty"`
	PortalOptionID    uint    `json:"portal_option_id" validate:"omitempty"`
	RegionOptionID    uint    `json:"region_option_id" validate:"omitempty"`
	InclusionOptionID uint    `json:"inclusion_option_id" validate:"omitempty"`
	LinkOptionID      uint    `json:"link_option_id" validate:"omitempty"`
	SpeedOptionID     uint    `json:"speed_option_id" validate:"omitempty"`
	SpecialOptionID   uint    `json:"special_option_id" validate:"omitempty"`
	AdvancedOptionIDs []uint  `json:"advanced_option_ids" validate:"omitempty"`
	PCWeight          int     `json:"pc_weight" validate:"omitempty,min=0"`
	MobileWeight      int     `json:"mobile_weight" validate:"omitempty,min=0"`
	PublishDuration   int     `json:"publish_duration" validate:"omitempty,min=0"`
	PublishRate       int     `json:"publish_rate" validate:"omitempty,min=0,max=100"`
	Power             float64 `json:"power" validate:"required,min=0"`
}

type EditSubmissionMediaRequest struct {
	Name              string `json:"name" validate:"required,max=100"`
	LogoURL           string `json:"logo_url" validate:"omitempty,max=500"`
	Remark            string `json:"remark" validate:"omitempty,max=1000"`
	Sort              int    `json:"sort" validate:"omitempty"`
	CaseURL           string `json:"case_url" validate:"omitempty,max=500"`
	SiteURL           string `json:"site_url" validate:"omitempty,max=500"`
	SogouPCWeight     int    `json:"sogou_pc_weight" validate:"omitempty,min=0"`
	SogouMobileWeight int    `json:"sogou_mobile_weight" validate:"omitempty,min=0"`
	So360PCWeight     int    `json:"so360_pc_weight" validate:"omitempty,min=0"`
	So360MobileWeight int    `json:"so360_mobile_weight" validate:"omitempty,min=0"`
	BingWeight        int    `json:"bing_weight" validate:"omitempty,min=0"`

	IndustryOptionID  uint   `json:"industry_option_id" validate:"omitempty"`
	PortalOptionID    uint   `json:"portal_option_id" validate:"omitempty"`
	RegionOptionID    uint   `json:"region_option_id" validate:"omitempty"`
	InclusionOptionID uint   `json:"inclusion_option_id" validate:"omitempty"`
	LinkOptionID      uint   `json:"link_option_id" validate:"omitempty"`
	SpeedOptionID     uint   `json:"speed_option_id" validate:"omitempty"`
	SpecialOptionID   uint   `json:"special_option_id" validate:"omitempty"`
	AdvancedOptionIDs []uint `json:"advanced_option_ids" validate:"omitempty"`

	PCWeight        int     `json:"pc_weight" validate:"omitempty,min=0"`
	MobileWeight    int     `json:"mobile_weight" validate:"omitempty,min=0"`
	PublishDuration int     `json:"publish_duration" validate:"omitempty,min=0"`
	PublishRate     int     `json:"publish_rate" validate:"omitempty,min=0,max=100"`
	Power           float64 `json:"power" validate:"omitempty,min=0"`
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

type BatchUpdateSubmissionMediaStatusRequest struct {
	IDs    []uint `json:"ids" validate:"required,min=1"`
	Status int    `json:"status" validate:"oneof=0 1"`
}
