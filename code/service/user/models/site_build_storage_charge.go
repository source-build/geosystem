package models

import "github.com/source-build/go-fit"

type SiteBuildStorageCharge struct {
	fit.Model
	TenantId    string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index:idx_site_build_storage_charge_owner,priority:1;comment:租户id"`
	UserId      uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;index:idx_site_build_storage_charge_owner,priority:2;comment:用户id"`
	BuildId     uint   `json:"build_id,omitempty" gorm:"type:bigint;not null;index:idx_site_build_storage_charge_owner,priority:3;comment:构建id"`
	StorageKey  string `json:"storage_key,omitempty" gorm:"type:varchar(512);not null;comment:对象存储key"`
	SizeBytes   int64  `json:"size_bytes,omitempty" gorm:"type:bigint;not null;comment:实际字节数"`
	OperationId string `json:"operation_id,omitempty" gorm:"type:varchar(160);not null;uniqueIndex;comment:幂等操作id"`
	Status      string `json:"status,omitempty" gorm:"type:varchar(32);not null;default:'charged';comment:记账状态"`
}

func (SiteBuildStorageCharge) TableName() string {
	return "sourcebuild-geo-site-build-storage-charge"
}
