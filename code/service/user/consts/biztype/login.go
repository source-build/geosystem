package biztype

type UserLoginEnvType string

const (
	UserEnvTypeTypeWeb UserLoginEnvType = "WEB"

	UserEnvTypeTypeH5 UserLoginEnvType = "H5"

	UserEnvTypeWeChatH5 UserLoginEnvType = "WX_H5"

	UserEnvTypeWeChatMp UserLoginEnvType = "WX_MP"

	UserEnvTypeAlipayMp UserLoginEnvType = "ALIPAY_MP"
)

func (t UserLoginEnvType) Abbr() string {
	switch t {
	case UserEnvTypeTypeWeb:
		return "W"
	case UserEnvTypeTypeH5:
		return "H"
	case UserEnvTypeWeChatH5:
		return "W_H5"
	case UserEnvTypeWeChatMp:
		return "W_MP"
	case UserEnvTypeAlipayMp:
		return "A_MP"
	default:
		return "H"
	}
}

func AbbrConvertUserLoginEnvType(t string) UserLoginEnvType {
	switch t {
	case "W":
		return UserEnvTypeTypeWeb
	case "H":
		return UserEnvTypeTypeH5
	case "W_H5":
		return UserEnvTypeWeChatH5
	case "W_MP":
		return UserEnvTypeWeChatMp
	case "ALIPAY_MP":
		return UserEnvTypeAlipayMp
	default:
		return UserEnvTypeTypeH5
	}
}

type UserLoginMethod string

const (
	UserLoginMethodWechatH5 UserLoginMethod = "WX_H5"

	UserLoginMethodWechatMp UserLoginMethod = "WX_MP"

	UserLoginMethodAlipayMp UserLoginMethod = "ALIPAY_MP"

	UserLoginMethodPhoneCapt UserLoginMethod = "PHONE_CAPT"

	UserLoginMethodAdmin UserLoginMethod = "ADMIN"
)
