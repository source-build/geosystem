package admlogic

import (
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantPricingLogic struct {
	DB *gorm.DB
}

// SyncTenantPricing 同步租户定价（应用到所有租户）
func (l *TenantPricingLogic) SyncTenantPricing(req admreq.SyncTenantPricingRequest) (any, error) {
	updates := map[string]any{
		"ai_diagnose_task_price":          req.AiDiagnoseTaskPrice,
		"ai_diagnose_task_optimize_price": req.AiDiagnoseTaskOptimizePrice,
		"ai_distillation_extension_price": req.AiDistillationExtensionPrice,
		"ai_creation_base_price":          req.AiCreationBasePrice,
		"ai_creation_per_article_price":   req.AiCreationPerArticlePrice,
		"site_build_base_price":           req.SiteBuildBasePrice,
		"site_build_extra_page_price":     req.SiteBuildExtraPagePrice,
		"site_build_free_pages":           req.SiteBuildFreePages,
		"site_refinement_page_price":      req.SiteRefinementPagePrice,
	}
	if req.SeoDiagnoseTaskPrice != nil {
		updates["seo_diagnose_task_price"] = *req.SeoDiagnoseTaskPrice
	}
	if req.SpecialDiagnoseTaskPrice != nil {
		updates["special_diagnose_task_price"] = *req.SpecialDiagnoseTaskPrice
	}
	err := l.DB.Model(&models.TenantPricing{}).Where("tenant_id IS NOT NULL").Updates(updates).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "同步定价失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
