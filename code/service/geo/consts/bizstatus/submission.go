package bizstatus

const BizTypeSubmissionProviderOrder = "submission_provider_order"

type SubmissionType int

const (
	SubmissionTypeIndustry SubmissionType = iota + 1

	SubmissionTypePortal

	SubmissionTypeRegion

	SubmissionTypeEntry

	SubmissionTypeInclusion

	SubmissionTypeLink

	SubmissionTypeSpeed

	SubmissionTypeSpecial

	SubmissionTypeAdvanced

	SubmissionTypePrice
)

var SubmissionTypeOrder = []SubmissionType{
	SubmissionTypeIndustry,
	SubmissionTypePortal,
	SubmissionTypeRegion,
	SubmissionTypeEntry,
	SubmissionTypeInclusion,
	SubmissionTypeLink,
	SubmissionTypeSpeed,
	SubmissionTypeSpecial,
	SubmissionTypeAdvanced,
	SubmissionTypePrice,
}

var SubmissionTypeNames = map[SubmissionType]string{
	SubmissionTypeIndustry:  "行业领域",
	SubmissionTypePortal:    "综合门户",
	SubmissionTypeRegion:    "所在地区",
	SubmissionTypeEntry:     "入口级别",
	SubmissionTypeInclusion: "收录情况",
	SubmissionTypeLink:      "链接类型",
	SubmissionTypeSpeed:     "发稿速度",
	SubmissionTypeSpecial:   "特殊行业",
	SubmissionTypeAdvanced:  "高级选项",
	SubmissionTypePrice:     "价格排序",
}

type SubmissionSingleMediaOrderStatus int

const (
	SubmissionSingleMediaOrderStatusPendingClaim SubmissionSingleMediaOrderStatus = iota + 1

	SubmissionSingleMediaOrderStatusProcessing

	SubmissionSingleMediaOrderStatusCompleted

	SubmissionSingleMediaOrderStatusRefunded
)

type SubmissionSingleMediaOrderItemStatus int

const (
	SubmissionSingleMediaOrderItemStatusPendingPublishing SubmissionSingleMediaOrderItemStatus = iota + 1

	SubmissionSingleMediaOrderItemStatusPublished

	SubmissionSingleMediaOrderItemStatusRefunded
)

type SubmissionProviderOrderStatus int

const (
	SubmissionProviderOrderStatusPending SubmissionProviderOrderStatus = iota + 1

	SubmissionProviderOrderStatusProcessing

	SubmissionProviderOrderStatusPublished

	SubmissionProviderOrderStatusRefunding

	SubmissionProviderOrderStatusException

	SubmissionProviderOrderStatusCompleted

	SubmissionProviderOrderStatusRefunded

	SubmissionProviderOrderStatusClosed
)

func (s SubmissionProviderOrderStatus) IsTerminal() bool {
	switch s {
	case SubmissionProviderOrderStatusCompleted,
		SubmissionProviderOrderStatusRefunded,
		SubmissionProviderOrderStatusClosed:
		return true
	default:
		return false
	}
}

type SubmissionProviderOrderAction int

const (
	SubmissionProviderOrderActionNone SubmissionProviderOrderAction = iota

	SubmissionProviderOrderActionSubmitProvider

	SubmissionProviderOrderActionConsumeUserFrozenPower

	SubmissionProviderOrderActionReleaseUserFrozenPower

	SubmissionProviderOrderActionFreezeTenantRefundPower

	SubmissionProviderOrderActionSubmitProviderRefund

	SubmissionProviderOrderActionReleaseTenantRefundPower

	SubmissionProviderOrderActionSettleSubmissionRefund

	SubmissionProviderOrderActionSubmitProviderUrge

	SubmissionProviderOrderActionSubmitProviderWithdraw
)

type SubmissionProviderOrderUserPowerStatus int

const (
	SubmissionProviderOrderUserPowerStatusFrozen SubmissionProviderOrderUserPowerStatus = iota + 1

	SubmissionProviderOrderUserPowerStatusDeducting

	SubmissionProviderOrderUserPowerStatusDeducted

	SubmissionProviderOrderUserPowerStatusReleasing

	SubmissionProviderOrderUserPowerStatusReleased

	SubmissionProviderOrderUserPowerStatusRefunding

	SubmissionProviderOrderUserPowerStatusRefunded

	SubmissionProviderOrderUserPowerStatusException
)

type SubmissionProviderOrderTenantRefundPowerStatus int

const (
	SubmissionProviderOrderTenantRefundPowerStatusNone SubmissionProviderOrderTenantRefundPowerStatus = iota

	SubmissionProviderOrderTenantRefundPowerStatusFrozen

	SubmissionProviderOrderTenantRefundPowerStatusReleasing

	SubmissionProviderOrderTenantRefundPowerStatusReleased

	SubmissionProviderOrderTenantRefundPowerStatusTransferring

	SubmissionProviderOrderTenantRefundPowerStatusTransferred

	SubmissionProviderOrderTenantRefundPowerStatusException
)

type CemamarketingSubmissionProviderStatus int

const (
	CemamarketingSubmissionProviderStatusUnknown CemamarketingSubmissionProviderStatus = iota

	CemamarketingSubmissionProviderStatusUnprocessed

	CemamarketingSubmissionProviderStatusAccepted

	CemamarketingSubmissionProviderStatusPublished

	CemamarketingSubmissionProviderStatusRefundRequested

	CemamarketingSubmissionProviderStatusRefundRejected

	CemamarketingSubmissionProviderStatusWithdrawn
)
