package tenantreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type AccountRecordListRequest struct {
	types.PageRequest
	AccountType biztype.TenantAccountType `form:"account_type" validate:"omitempty,oneof=balance"`
	Type        biztype.TenantRecordType  `form:"type" validate:"omitempty,max=32"`
	BizType     string                    `form:"biz_type" validate:"omitempty,max=32"`
}
