package tenantmemberreq

import "sourcebuild.cn/code/microservices/internal/types"

type QuerySubmissionSingleMediaOrderListRequest struct {
	types.PageRequest
	OrderNo *uint64 `form:"order_no" json:"order_no" validate:"omitempty"`
	MediaID *uint   `form:"media_id" json:"media_id" validate:"omitempty"`
	Status  *int    `form:"status" json:"status" validate:"omitempty,oneof=1 2 3 4"`
	UserID  *uint   `form:"user_id" json:"user_id" validate:"omitempty"`
	Mine    *bool   `form:"mine" json:"mine" validate:"omitempty"`
}

type PublishSubmissionSingleMediaOrderItemRequest struct {
	ID             uint   `form:"id" json:"id" validate:"required,gt=0"`
	PublishURL     string `form:"publish_url" json:"publish_url" validate:"required"`
	PublishAccount string `form:"publish_account" json:"publish_account" validate:"omitempty"`
}

type RefundSubmissionSingleMediaOrderItemRequest struct {
	ID           uint   `form:"id" json:"id" validate:"required,gt=0"`
	RefundRemark string `form:"refund_remark" json:"refund_remark" validate:"omitempty"`
}

type RefundSubmissionSingleMediaOrderRequest struct {
	Remark string `form:"remark" json:"remark" validate:"omitempty"`
}
