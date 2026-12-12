package mediarelease

import "sourcebuild.cn/code/microservices/internal/types"

type QuerySubmissionSingleMediaOrderListRequest struct {
	types.PageRequest
	OrderNo *uint64 `form:"order_no" json:"order_no" validate:"omitempty"`
	MediaID *uint   `form:"media_id" json:"media_id" validate:"omitempty"`
	Status  *int    `form:"status" json:"status" validate:"omitempty,oneof=1 2 3 4"`
}
