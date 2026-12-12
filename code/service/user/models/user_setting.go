package models

import "github.com/source-build/go-fit"

type UserSetting struct {
	fit.Model
	UserId                  uint   `json:"user_id,omitempty" gorm:"unique"`
	User                    User   `json:"-" gorm:"foreignKey:UserId"`
	TenantId                string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id(6位数)"`
	AIDiagnoseMaxConcurrent uint8  `json:"ai_diagnose_max_concurrent" gorm:"type:tinyint;not null;default:5;comment:AI诊断任务最大并发数量"`
	CloudStorageQuota       int64  `json:"cloud_storage_quota" gorm:"type:bigint;not null;comment:云空间容量(字节)"`
	CloudStorageUsed        int64  `json:"cloud_storage_used" gorm:"type:bigint;not null;comment:云空间已使用(字节)"`
}

const DefaultCloudStorageQuota int64 = 1073741824

func (UserSetting) TableName() string { return "sourcebuild-geo-user-setting" }
