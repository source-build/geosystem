package tenantuserreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
)

type AccountRecordListRequest struct {
	types.PageRequest
	Type    string `form:"type" json:"type" validate:"omitempty,oneof=income expense"`
	BizType string `form:"biz_type" json:"biz_type" validate:"omitempty,max=64"`
}

type AccountHeatmapRequest struct {
	Days int `form:"days" json:"days" validate:"omitempty,min=7,max=365"`
}
