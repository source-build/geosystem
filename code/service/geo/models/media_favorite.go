package models

import "github.com/source-build/go-fit"

type MediaFavoriteGroup struct {
	fit.Model
	TenantID string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index:idx_mfg_owner,priority:1;comment:租户id"`
	UserID   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;index:idx_mfg_owner,priority:2;comment:用户id"`
	Name     string `json:"name,omitempty" gorm:"type:varchar(50);not null;comment:分组名称"`
}

func (MediaFavoriteGroup) TableName() string {
	return "sourcebuild-geo-media-favorite-group"
}

type MediaFavorite struct {
	fit.Model
	TenantID string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index:idx_mf_owner,priority:1;uniqueIndex:idx_mf_unique,priority:1;comment:租户id"`
	UserID   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;index:idx_mf_owner,priority:2;comment:用户id"`
	GroupID  uint   `json:"group_id,omitempty" gorm:"type:bigint;not null;index:idx_mf_group;uniqueIndex:idx_mf_unique,priority:2;comment:分组id"`
	MediaID  uint   `json:"media_id,omitempty" gorm:"type:bigint;not null;uniqueIndex:idx_mf_unique,priority:3;comment:租户媒体id"`
}

func (MediaFavorite) TableName() string {
	return "sourcebuild-geo-media-favorite"
}
