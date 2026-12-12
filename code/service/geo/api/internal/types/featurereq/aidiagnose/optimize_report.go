package aidiagnose

import "sourcebuild.cn/code/microservices/internal/types"

type UnlockAIDiagnoseOptimizeReportRequest struct {
	DiagnoseTaskID uint `form:"diagnose_task_id" json:"diagnose_task_id" validate:"required"`
}

type GetAIDiagnoseOptimizeReportListRequest struct {
	types.PageRequest
	DiagnoseTaskID uint   `form:"diagnose_task_id" json:"diagnose_task_id" validate:"required"`
	Status         *uint8 `form:"status" json:"status" validate:"omitempty,oneof=1 2 3 4"`
}
