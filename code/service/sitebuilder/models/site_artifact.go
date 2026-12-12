package models

import "github.com/source-build/go-fit"

type SiteArtifact struct {
	fit.Model
	TenantID     string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	BuildID      uint   `json:"build_id,omitempty" gorm:"type:bigint;not null;index;uniqueIndex:idx_site_artifact_build_storage;comment:构建任务ID"`
	ProjectID    uint   `json:"project_id,omitempty" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	ArtifactType string `json:"artifact_type,omitempty" gorm:"type:varchar(32);not null;comment:产物类型(html页面/asset素材/script页面脚本)"`
	StorageKey   string `json:"storage_key,omitempty" gorm:"type:varchar(512);not null;default:'';uniqueIndex:idx_site_artifact_build_storage;comment:存储键"`
	Checksum     string `json:"checksum,omitempty" gorm:"type:varchar(128);not null;default:'';comment:校验值"`
}

func (SiteArtifact) TableName() string {
	return "sourcebuild-geo-site-artifact"
}
