package featurereq

type DashboardOverviewRequest struct {
	Days int `form:"days" validate:"omitempty,oneof=7 30 90"`
}
