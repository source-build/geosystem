package admreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type QueryTenantAccountListRequest struct {
	types.PageRequest
	TenantId   string `form:"tenant_id" validate:"max=6"`
	TenantName string `form:"tenant_name" validate:"max=64"`
}

type UpdateTenantBalanceRequest struct {
	TenantId string                   `json:"tenant_id" validate:"required,max=6"`
	Amount   float64                  `json:"amount" validate:"required,gt=0"`
	Type     biztype.TenantRecordType `json:"type" validate:"required,oneof=balance_inc balance_dec"`
	Remarks  string                   `json:"remarks" validate:"max=255"`
}
