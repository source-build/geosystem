package wechatkeys

type Wechat struct {
	dir string
}

func NewWechat() *Wechat {
	return &Wechat{dir: "WECHAT"}
}

func (p Wechat) join(str string) string {
	return p.dir + ":" + str
}

func (p Wechat) AccessTokenKey() string {
	return p.join("A_T")
}

func (p Wechat) JsapiTicketKey() string {
	return p.join("J_T")
}

func (p Wechat) AccessTokenKeyMp() string {
	return p.join("A_T_MP")
}
