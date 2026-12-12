package types

type UpdateSettingsBusinessConfigRequest struct {
	CareOrderPlatformServiceFeeRate      uint8 `json:"care_order_platform_service_fee_rate" validate:"max=98"`
	CareOrderPlatformServiceFeeThreshold int   `json:"care_order_platform_service_fee_threshold"`

	CareOrderCancelServiceFeeRateGt12hour uint8 `json:"care_order_cancel_service_fee_rate_gt_12_hour" validate:"max=98"`
	CareOrderCancelServiceFeeRateGt6hour  uint8 `json:"care_order_cancel_service_fee_rate_gt_6_hour" validate:"max=98"`
	CareOrderCancelServiceFeeRateLt6hour  uint8 `json:"care_order_cancel_service_fee_rate_lt_6_hour" gorm:"type:tinyint;not null;default:0;comment:" validate:"max=98"`

	CareOrderUserCancelPlatformServiceFeeRate uint8 `json:"care_order_user_cancel_platform_service_fee_rate" validate:"max=80"`
}
