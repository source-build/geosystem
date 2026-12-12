package tenantreq

import "sourcebuild.cn/code/microservices/internal/types"

type CreateRedemptionCodeRequest struct {
	Amount   float64 `json:"amount" validate:"required,gt=0"`
	Quantity int     `json:"quantity" validate:"required,min=1,max=500"`
	Remark   string  `json:"remark" validate:"omitempty,max=255"`
}

type QueryRedemptionCodeListRequest struct {
	types.PageRequest
	Status *int `form:"status" json:"status" validate:"omitempty,oneof=0 1 2"`
}
