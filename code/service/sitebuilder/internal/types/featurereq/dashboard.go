package featurereq

type QueryDashboardRequest struct {
	Days int `form:"days" validate:"omitempty,oneof=7 30 90"`
}
