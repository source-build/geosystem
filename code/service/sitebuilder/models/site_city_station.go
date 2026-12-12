package models

import "github.com/source-build/go-fit"

type SiteCityStation struct {
	fit.Model
	TenantID         string `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID    uint   `json:"creator_user_id" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	RootProjectID    uint   `json:"root_project_id" gorm:"type:bigint;not null;index;comment:总站项目ID"`
	StationProjectID uint   `json:"station_project_id" gorm:"type:bigint;not null;uniqueIndex;comment:城市分站项目ID"`
	CityCode         int64  `json:"city_code" gorm:"type:bigint;not null;comment:城市行政代码"`
	CityName         string `json:"city_name" gorm:"type:varchar(100);not null;comment:城市名称"`
	CitySlug         string `json:"city_slug" gorm:"type:varchar(40);not null;comment:城市域名标识"`
	LocalFacts       string `json:"local_facts" gorm:"type:text;not null;default:'';comment:城市专属资料JSON（兼容旧纯文本）"`
}

func (SiteCityStation) TableName() string {
	return "sourcebuild-geo-site-city-station"
}
