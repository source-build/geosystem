package aidiagnose

import "sourcebuild.cn/code/microservices/internal/types"

type CreateAIDiagnoseTaskRequest struct {
	Name             string   `form:"name" json:"name" validate:"required,min=1,max=100"`
	IndustryKeywords []string `form:"industry_keywords" json:"industry_keywords" validate:"required,min=1,max=20"`
	AiPlatforms      []string `form:"ai_platforms" json:"ai_platforms" validate:"required,min=1,max=10"`
	CityCode         int64    `form:"city_code" json:"city_code"`
	CityName         string   `form:"city_name" json:"city_name" validate:"max=32"`
}

type CancelAIDiagnoseTaskRequest struct {
	TaskId uint `form:"task_id" json:"task_id" validate:"required"`
}

type AdminCancelAIDiagnoseTaskRequest struct {
	TaskId uint   `form:"task_id" json:"task_id" validate:"required"`
	Reason string `form:"reason" json:"reason" validate:"omitempty,max=100"`
	Refund bool   `form:"refund" json:"refund"`
}

type GetDiagnosisReportListRequest struct {
	types.PageRequest
	Name    string `form:"name" json:"name" validate:"omitempty,max=100"`
	Status  *uint8 `form:"status" json:"status" validate:"omitempty,oneof=1 2 3 4 5 6 7 9"`
	OwnOnly bool   `form:"own_only" json:"own_only"`
}
