package biztype

type PlatformIDPrefix string

const (
	PlatformIDPrefixAdmin    PlatformIDPrefix = "1"
	PlatformIDPrefixUser     PlatformIDPrefix = "2"
	PlatformIDPrefixMerchant PlatformIDPrefix = "3"
)

type UserIdentityType string

const (
	UserIdentityTypeAdmin UserIdentityType = "ADMIN"

	UserIdentityTypeTenant UserIdentityType = "TENANT"

	UserIdentityTypeUserPhone    UserIdentityType = "USER_PHONE"
	UserIdentityTypeUserWeChatMp UserIdentityType = "USER_WX_MP"
	UserIdentityTypeUserAlipayMp UserIdentityType = "USER_ALIPAY_MP"
	UserIdentityTypeUserWeChatH5 UserIdentityType = "USER_WX_C"

	UserIdentityTypeMerchantPhone    UserIdentityType = "MCH_PHONE"
	UserIdentityTypeMerchantWeChatMp UserIdentityType = "MCH_WX_MP"
	UserIdentityTypeOfficialAccount  UserIdentityType = "MCH_WX_C"
)
