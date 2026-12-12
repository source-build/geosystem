package models

import "github.com/source-build/go-fit"

type TenantSubmissionMedia struct {
	fit.Model
	TenantID          string `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;uniqueIndex:idx_tenant_media;comment:租户id"`
	MediaID           uint   `json:"media_id,omitempty" gorm:"type:bigint;index;uniqueIndex:idx_tenant_media;comment:系统模版媒体id"`
	Name              string `json:"name,omitempty" gorm:"type:varchar(100);not null;comment:媒体名称"`
	LogoURL           string `json:"logo_url,omitempty" gorm:"type:varchar(255);comment:媒体logo"`
	Remark            string `json:"remark,omitempty" gorm:"type:varchar(1000);comment:备注"`
	Sort              int    `json:"sort,omitempty" gorm:"type:integer;default:0;comment:排序,值大靠前"`
	CaseURL           string `json:"case_url,omitempty" gorm:"type:varchar(500);comment:案例链接"`
	SiteURL           string `json:"site_url,omitempty" gorm:"type:varchar(500);comment:站点链接(目标站点地址)"`
	SogouPCWeight     int    `json:"sogou_pc_weight,omitempty" gorm:"type:smallint;default:0;comment:搜狗PC权重"`
	SogouMobileWeight int    `json:"sogou_mobile_weight,omitempty" gorm:"type:smallint;default:0;comment:搜狗移动端权重"`
	So360PCWeight     int    `json:"so360_pc_weight,omitempty" gorm:"type:smallint;default:0;comment:360PC权重"`
	So360MobileWeight int    `json:"so360_mobile_weight,omitempty" gorm:"type:smallint;default:0;comment:360移动端权重"`
	BingWeight        int    `json:"bing_weight,omitempty" gorm:"type:smallint;default:0;comment:必应权重"`
	PCWeight          int    `json:"pc_weight,omitempty" gorm:"type:smallint;default:0;comment:百度PC权重"`
	MobileWeight      int    `json:"mobile_weight,omitempty" gorm:"type:smallint;default:0;comment:百度移动权重"`

	IndustryOptionID  uint `json:"industry_option_id,omitempty" gorm:"type:bigint;index;comment:行业领域选项id"`
	PortalOptionID    uint `json:"portal_option_id,omitempty" gorm:"type:bigint;index;comment:综合门户选项id"`
	RegionOptionID    uint `json:"region_option_id,omitempty" gorm:"type:bigint;index;comment:所在地区选项id"`
	InclusionOptionID uint `json:"inclusion_option_id,omitempty" gorm:"type:bigint;index;comment:收录情况选项id"`
	LinkOptionID      uint `json:"link_option_id,omitempty" gorm:"type:bigint;index;comment:链接类型选项id"`
	SpeedOptionID     uint `json:"speed_option_id,omitempty" gorm:"type:bigint;index;comment:发稿速度选项id"`
	SpecialOptionID   uint `json:"special_option_id,omitempty" gorm:"type:bigint;index;comment:特殊行业选项id"`

	AdvancedOptionIDs string  `json:"advanced_option_ids,omitempty" gorm:"type:jsonb;comment:高级选项id列表"`
	PublishDuration   int     `json:"publish_duration,omitempty" gorm:"type:integer;default:0;comment:预计发稿时长(秒)"`
	PublishRate       int     `json:"publish_rate,omitempty" gorm:"type:smallint;default:0;comment:出稿率(0-100)"`
	Power             float64 `json:"power,omitempty" gorm:"type:decimal(10,2);default:0;comment:算力"`
	Status            int8    `json:"status,omitempty" gorm:"type:smallint;comment:状态 0:下架 1:上架"`
}

func (TenantSubmissionMedia) TableName() string {
	return "sourcebuild-geo-tenant-submission-media"
}
