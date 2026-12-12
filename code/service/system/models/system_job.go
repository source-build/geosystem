package models

import "github.com/source-build/go-fit"

type SystemJob struct {
	fit.Model

	ServiceCode string `json:"service_code" gorm:"type:varchar(64);not null;uniqueIndex:idx_system_job;index:idx_system_job_service_enabled;comment:服务标识"`
	JobCode     string `json:"job_code" gorm:"type:varchar(128);not null;uniqueIndex:idx_system_job;comment:任务标识"`
	JobName     string `json:"job_name" gorm:"type:varchar(128);not null;comment:任务名称"`
	CronSpec    string `json:"cron_spec" gorm:"type:varchar(128);not null;comment:五字段cron表达式"`
	Version     uint64 `json:"version" gorm:"type:bigint;not null;default:1;comment:配置版本"`
	UpdatedBy   uint   `json:"updated_by,omitempty" gorm:"type:bigint;not null;default:0;comment:最后修改人"`
	Description string `json:"description,omitempty" gorm:"type:varchar(512);comment:任务说明"`
	Enabled     bool   `json:"enabled" gorm:"type:boolean;not null;default:false;index:idx_system_job_service_enabled;comment:是否启用"`
}

func (SystemJob) TableName() string {
	return "sourcebuild-geo-system-job"
}
