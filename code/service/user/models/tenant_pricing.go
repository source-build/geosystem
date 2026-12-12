package models

import (
	"github.com/source-build/go-fit"
)

type TenantPricing struct {
	fit.Model
	UserId                      uint    `json:"user_id,omitempty"`
	User                        User    `json:"-" gorm:"foreignKey:UserId"`
	TenantId                    string  `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id(6位数)"`
	AiDiagnoseTaskPrice         float64 `json:"ai_diagnose_task_price,omitempty" gorm:"type:decimal(10,2);comment:AI诊断任务单次消费金额，单位:算力，不含优化建议"`
	SeoDiagnoseTaskPrice        float64 `json:"seo_diagnose_task_price" gorm:"type:decimal(10,2);not null;default:0;comment:SEO检测每个平台单次算力"`
	SpecialDiagnoseTaskPrice    float64 `json:"special_diagnose_task_price" gorm:"type:decimal(10,2);not null;default:0;comment:专项诊断每个关键词每个平台的算力"`
	AiDiagnoseTaskOptimizePrice float64 `json:"ai_diagnose_task_optimize_price,omitempty" gorm:"type:decimal(10,2);comment:AI诊断任务优化建议金额，单位:算力"`

	AiDistillationExtensionPrice float64 `json:"ai_distillation_extension_price,omitempty" gorm:"type:decimal(10,2);comment:AI蒸馏拓展单次消费金额，单位:算力"`

	AiCreationBasePrice       float64 `json:"ai_creation_base_price,omitempty" gorm:"type:decimal(10,2);comment:AI创作起始价，单位:算力"`
	AiCreationPerArticlePrice float64 `json:"ai_creation_per_article_price,omitempty" gorm:"type:decimal(10,2);comment:AI创作每篇文章价格，单位:算力"`

	SiteBuildBasePrice      float64 `json:"site_build_base_price,omitempty" gorm:"type:decimal(10,2);comment:AI建站发布基础价，单位:算力"`
	SiteBuildExtraPagePrice float64 `json:"site_build_extra_page_price,omitempty" gorm:"type:decimal(10,2);comment:AI建站超出包含页数后每页单价，单位:算力"`
	SiteBuildFreePages      float64 `json:"site_build_free_pages,omitempty" gorm:"type:decimal(10,2);comment:AI建站发布基础价包含页数"`
	SiteRefinementPagePrice float64 `json:"site_refinement_page_price,omitempty" gorm:"type:decimal(10,2);comment:AI站点优化每百万Token价格，单位:算力"`
}

func (TenantPricing) TableName() string {
	return "sourcebuild-geo-tenant-pricing"
}
