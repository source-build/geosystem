package pushlogic

import "encoding/xml"

type WechatResponseTextMsg struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string
	FromUserName string
	CreateTime   int64
	MsgType      string
	Content      string
}

type WechatResponseNewsMsg struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string
	FromUserName string
	CreateTime   int64
	MsgType      string
	ArticleCount int
	Articles     []WechatResponseNewsArticle `xml:"Articles>item"`
}

type WechatResponseNewsArticle struct {
	Title       string
	Description string
	PicUrl      string
	Url         string
}
