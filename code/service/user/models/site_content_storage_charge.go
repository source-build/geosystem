package models

import "github.com/source-build/go-fit"

type SiteContentStorageCharge struct {
	fit.Model
	TenantId    string `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	UserId      uint   `json:"user_id" gorm:"type:bigint;not null;index;comment:用户ID"`
	ProjectId   uint   `json:"project_id" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	StorageKey  string `json:"storage_key" gorm:"type:varchar(512);not null;default:'';comment:对象存储键"`
	SizeBytes   int64  `json:"size_bytes" gorm:"type:bigint;not null;default:0;comment:实际字节数"`
	OperationId string `json:"operation_id" gorm:"type:varchar(160);not null;uniqueIndex;comment:幂等操作ID"`
	Status      string `json:"status" gorm:"type:varchar(32);not null;comment:容量状态(charged已记账/released已释放)"`
}

func (SiteContentStorageCharge) TableName() string {
	return "sourcebuild-geo-site-content-storage-charge"
}
