package featurereq

import "sourcebuild.cn/code/microservices/internal/types"

type QuerySiteAnalyticsRequest struct {
	StartDate string `form:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `form:"end_date" validate:"omitempty,datetime=2006-01-02"`
	Dimension string `form:"dimension" validate:"omitempty,oneof=page referrer source medium campaign device host"`
	Limit     int    `form:"limit" validate:"min=0,max=100"`
}

type QuerySiteAnalyticsEventsRequest struct {
	types.PageRequest
	StartDate string `form:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `form:"end_date" validate:"omitempty,datetime=2006-01-02"`
	ClientIP  string `form:"client_ip" validate:"max=45"`
}
