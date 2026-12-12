package types

type LogQueryRequest struct {
	Page        int    `form:"page" validate:"required,min=1"`
	PageSize    int    `form:"page_size" validate:"required,min=5,max=100"`
	NoTotal     bool   `form:"no_total"`
	Keyword     string `form:"keyword" validate:"max=255"`
	ServiceName string `form:"service_name" validate:"max=64"`
	ServiceRole string `form:"service_role" validate:"max=32"`
	LogSource   string `form:"log_source" validate:"max=32"`
	LogLevel    string `form:"level" validate:"max=32"`
	StartTime   string `form:"start_time" validate:"max=64"`
	EndTime     string `form:"end_time" validate:"max=64"`
}

func (r *LogQueryRequest) Offset() int {
	return (r.Page - 1) * r.PageSize
}
