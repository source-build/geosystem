package mediarelease

import "sourcebuild.cn/code/microservices/internal/types"

type CreateSmartPublishTaskRequest struct {
	Name           string  `json:"name" validate:"required,max=100"`
	IdempotencyKey string  `json:"idempotency_key" validate:"required,max=64"`
	GroupID        uint    `json:"group_id" validate:"required"`
	ArticleClassID uint    `json:"article_class_id" validate:"required"`
	StartTime      string  `json:"start_time" validate:"required,datetime=2006-01-02"`
	EndTime        string  `json:"end_time" validate:"required,datetime=2006-01-02"`
	DailyCount     int     `json:"daily_count" validate:"required,min=1"`
	Dedup          bool    `json:"dedup"`
	TotalBudget    float64 `json:"total_budget" validate:"required,gt=0"`
	Remark         string  `json:"remark" validate:"omitempty,max=500"`
}

type QuerySmartPublishTaskListRequest struct {
	types.PageRequest
	Status *int `form:"status" json:"status" validate:"omitempty,oneof=1 2 3 4"`
}

type CancelSmartPublishTaskRequest struct {
	CancelReason string `json:"cancel_reason" validate:"omitempty,max=500"`
}
