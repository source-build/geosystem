package models

import "github.com/source-build/go-fit"

type SiteBuildObject struct {
	fit.Model
	BuildID      uint   `json:"-" gorm:"type:bigint;not null;index;uniqueIndex:idx_site_build_object;comment:构建任务ID"`
	StorageKey   string `json:"-" gorm:"type:varchar(512);not null;uniqueIndex:idx_site_build_object;comment:构建对象存储键"`
	SourceKey    string `json:"-" gorm:"type:varchar(512);not null;default:'';comment:冻结媒体来源键"`
	SourceETag   string `json:"-" gorm:"type:varchar(128);not null;default:'';comment:复制来源对象ETag"`
	ArtifactType string `json:"-" gorm:"type:varchar(32);not null;comment:对象类型asset或html或script"`
	Checksum     string `json:"-" gorm:"type:varchar(128);not null;default:'';comment:对象校验值素材ETag或文档SHA256"`
	SizeBytes    int64  `json:"-" gorm:"type:bigint;not null;default:0;comment:对象字节数"`
	OperationID  string `json:"-" gorm:"type:varchar(160);not null;comment:容量记账幂等键"`
	State        string `json:"-" gorm:"type:varchar(32);not null;default:'pending';comment:对象状态pending待写charged已记账cleanup_pending待清理released已释放"`
	LastError    string `json:"-" gorm:"type:text;not null;default:'';comment:对象处理错误"`
}

func (SiteBuildObject) TableName() string { return "sourcebuild-geo-site-build-object" }
