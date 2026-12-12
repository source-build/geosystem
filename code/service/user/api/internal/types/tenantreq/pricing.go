package tenantreq

type UpdateTenantPricingRequest struct {
	AiDiagnoseTaskPrice          float64  `json:"ai_diagnose_task_price" validate:"gte=0"`
	SeoDiagnoseTaskPrice         *float64 `json:"seo_diagnose_task_price" validate:"omitempty,gte=0,lte=999900"`
	SpecialDiagnoseTaskPrice     *float64 `json:"special_diagnose_task_price" validate:"omitempty,gte=0,lte=999900"`
	AiDiagnoseTaskOptimizePrice  float64  `json:"ai_diagnose_task_optimize_price" validate:"gte=0"`
	AiDistillationExtensionPrice float64  `json:"ai_distillation_extension_price" validate:"gte=0"`
	AiCreationBasePrice          float64  `json:"ai_creation_base_price" validate:"gte=0"`
	AiCreationPerArticlePrice    float64  `json:"ai_creation_per_article_price" validate:"gte=0"`
	SiteBuildBasePrice           float64  `json:"site_build_base_price" validate:"gte=0"`
	SiteBuildExtraPagePrice      float64  `json:"site_build_extra_page_price" validate:"gte=0"`
	SiteBuildFreePages           float64  `json:"site_build_free_pages" validate:"gte=0"`
	SiteRefinementPagePrice      float64  `json:"site_refinement_page_price" validate:"gte=0"`
}
