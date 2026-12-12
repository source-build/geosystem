package types

type CreateSystemJobRequest struct {
	ServiceCode string `json:"service_code" validate:"required,max=64"`
	JobCode     string `json:"job_code" validate:"required,max=128"`
	JobName     string `json:"job_name" validate:"required,max=128"`
	CronSpec    string `json:"cron_spec" validate:"required,max=128"`
	Enabled     *bool  `json:"enabled"`
	Description string `json:"description" validate:"max=512"`
}

type UpdateSystemJobRequest struct {
	JobName     string `json:"job_name" validate:"required,max=128"`
	CronSpec    string `json:"cron_spec" validate:"required,max=128"`
	Enabled     *bool  `json:"enabled"`
	Version     uint64 `json:"version" validate:"required,min=1"`
	Description string `json:"description" validate:"max=512"`
}

type SystemJobListRequest struct {
	Page        int    `form:"page" json:"page" validate:"required,min=1"`
	PageSize    int    `form:"page_size" json:"page_size" validate:"required,min=5,max=50"`
	NoTotal     bool   `form:"no_total" json:"no_total"`
	Keyword     string `form:"keyword" json:"keyword" validate:"max=255"`
	ServiceCode string `form:"service_code" json:"service_code" validate:"max=64"`
	Enabled     *bool  `form:"enabled" json:"enabled"`
}

func (r *SystemJobListRequest) Offset() int {
	return (r.Page - 1) * r.PageSize
}
