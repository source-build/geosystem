package pushreq

import "encoding/xml"

type WechatWebCheckEventPushRequest struct {
	Signature string `json:"signature,omitempty" form:"signature"`
	Timestamp string `json:"timestamp,omitempty" form:"timestamp"`
	Nonce     string `json:"nonce,omitempty" form:"nonce"`
	Echostr   string `json:"echostr,omitempty" form:"echostr"`
}

type WechatWebEventPushEncryptRequest struct {
	ToUserName string
	Encrypt    string
}

type WechatWebEventPushRequest struct {
	ToUserName   string `form:"to_user_name" json:"to_user_name,omitempty"`
	FromUserName string `form:"from_user_name" json:"from_user_name,omitempty"`
	Content      string `form:"content" json:"content,omitempty"`
	CreateTime   int64  `form:"create_time" json:"create_time,omitempty"`
	MsgType      string `form:"msg_type" json:"msg_type,omitempty"`
	Event        string `form:"event" json:"event,omitempty"`
	EventKey     string `form:"event_key" json:"event_key,omitempty"`
}

type WechatWebEventEncryptResponseBody struct {
	XMLName      xml.Name `xml:"xml"`
	Encrypt      CDATAText
	MsgSignature CDATAText
	TimeStamp    string
	Nonce        CDATAText
}

type CDATAText struct {
	Text string `xml:",innerxml"`
}
