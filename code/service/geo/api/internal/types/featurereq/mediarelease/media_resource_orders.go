package mediarelease

type OrderQuery struct {
	Page     int    `form:"page" binding:"min=1,max=10000"`
	PageSize int    `form:"page_size" binding:"min=1,max=100"`
	OrderNo  string `form:"order_no"`
	Keyword  string `form:"keyword"`
	Category int    `form:"provider_media_type"`
	Status   int    `form:"status"`
	Mode     int    `form:"submission_mode"`
	Start    string `form:"start_time"`
	End      string `form:"end_time"`
}

type MediaResourceOrderAction struct {
	Reason string `json:"reason" binding:"max=1000"`
}
