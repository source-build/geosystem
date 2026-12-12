package biztype

type TenantAccountType string

const (
	TenantAccountTypeBalance TenantAccountType = "balance"
)

type TenantRecordType string

const (
	TenantRecordRecharge                TenantRecordType = "recharge"
	TenantRecordConsume                 TenantRecordType = "consume"
	TenantRecordRefund                  TenantRecordType = "refund"
	TenantRecordTransferIn              TenantRecordType = "transfer_in"
	TenantRecordBalanceInc              TenantRecordType = "balance_inc"
	TenantRecordBalanceDec              TenantRecordType = "balance_dec"
	TenantRecordAllocate                TenantRecordType = "allocate"
	TenantRecordCardFreeze              TenantRecordType = "card_freeze"
	TenantRecordCardUnfreeze            TenantRecordType = "card_unfreeze"
	TenantRecordPreDeduct               TenantRecordType = "pre_deduct"
	TenantRecordReturnPreDeduct         TenantRecordType = "return_pre_deduct"
	TenantRecordDeductFrozen            TenantRecordType = "deduct_frozen"
	TenantRecordSubmissionRefundFreeze  TenantRecordType = "submission_refund_freeze"
	TenantRecordSubmissionRefundRelease TenantRecordType = "submission_refund_release"
	TenantRecordSubmissionRefundSettle  TenantRecordType = "submission_refund_settle"

	TenantRecordCommission  TenantRecordType = "commission"
	TenantRecordPriceDiff   TenantRecordType = "price_diff"
	TenantRecordWithdraw    TenantRecordType = "withdraw"
	TenantRecordTransferOut TenantRecordType = "transfer_out"
	TenantRecordClearing    TenantRecordType = "clearing"
)

type TenantOperatorRole string

const (
	TenantOperatorMaster TenantOperatorRole = "master_tenant"
	TenantOperatorSelf   TenantOperatorRole = "tenant"
	TenantOperatorSystem TenantOperatorRole = "system"
)

type UserAccountRecordType string

const (
	UserAccountRecordTypePreDeduct       UserAccountRecordType = "pre_deduct"
	UserAccountRecordTypeReturnPreDeduct UserAccountRecordType = "return_pre_deduct"
	UserAccountRecordTypeRecharge        UserAccountRecordType = "recharge"
	UserAccountRecordTypeDeductFrozen    UserAccountRecordType = "deduct_frozen"
	UserAccountRecordTypeRefund          UserAccountRecordType = "refund"
)
