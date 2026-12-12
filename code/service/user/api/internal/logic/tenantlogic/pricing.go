package tenantlogic

import (
	"fmt"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/models"
)

type PricingLogic struct {
	DB       *gorm.DB
	TenantId string
}

// UpdateTenantPricing 更新租户定价
func (l *PricingLogic) UpdateTenantPricing(req tenantreq.UpdateTenantPricingRequest) (any, error) {
	sysAiDiagnoseTaskPrice := viper.GetFloat64("pricing.ai_diagnose_task_price")
	sysAiDiagnoseTaskOptimizePrice := viper.GetFloat64("pricing.ai_diagnose_task_optimize_price")
	sysAiDistillationExtensionPrice := viper.GetFloat64("pricing.ai_distillation_extension_price")
	sysAiCreationBasePrice := viper.GetFloat64("pricing.ai_creation_base_price")
	sysAiCreationPerArticlePrice := viper.GetFloat64("pricing.ai_creation_per_article_price")
	sysSiteBuildBasePrice := viper.GetFloat64("pricing.site_build_base_price")
	sysSiteBuildExtraPagePrice := viper.GetFloat64("pricing.site_build_extra_page_price")
	sysSiteBuildFreePages := viper.GetFloat64("pricing.site_build_free_pages")
	sysSiteRefinementPagePrice := viper.GetFloat64("pricing.site_refinement_page_price")

	if req.AiDiagnoseTaskPrice < sysAiDiagnoseTaskPrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("AI诊断任务算力不能低于系统定价 %.2f 元", sysAiDiagnoseTaskPrice))
	}

	if req.AiDiagnoseTaskOptimizePrice < sysAiDiagnoseTaskOptimizePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("AI诊断优化建议算力不能低于系统定价 %.2f 元", sysAiDiagnoseTaskOptimizePrice))
	}

	if req.AiDistillationExtensionPrice < sysAiDistillationExtensionPrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("关键词蒸馏拓词算力不能低于系统定价 %.2f 元", sysAiDistillationExtensionPrice))
	}

	if req.AiCreationBasePrice < sysAiCreationBasePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("AI创作起始价不能低于系统定价 %.2f 元", sysAiCreationBasePrice))
	}

	if req.AiCreationPerArticlePrice < sysAiCreationPerArticlePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("AI创作每篇价不能低于系统定价 %.2f 元", sysAiCreationPerArticlePrice))
	}

	if req.SiteBuildBasePrice < sysSiteBuildBasePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("建站发布基础价不能低于系统定价 %.2f 元", sysSiteBuildBasePrice))
	}

	if req.SiteBuildExtraPagePrice < sysSiteBuildExtraPagePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("建站超页单价不能低于系统定价 %.2f 元", sysSiteBuildExtraPagePrice))
	}

	if req.SiteBuildFreePages < sysSiteBuildFreePages {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("建站包含页数不能低于系统定价 %.0f 页", sysSiteBuildFreePages))
	}

	if req.SiteRefinementPagePrice < sysSiteRefinementPagePrice {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("AI站点优化每百万Token算力不能低于系统定价 %.2f 算力", sysSiteRefinementPagePrice))
	}

	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Take(&pricing))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取定价信息失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "定价信息不存在")
	}

	if req.SeoDiagnoseTaskPrice != nil && *req.SeoDiagnoseTaskPrice < viper.GetFloat64("pricing.seo_diagnose_task_price") {
		return fres.ClientErrResp(fres.StatusClientErr, "SEO检测算力不能低于系统定价")
	}
	if req.SpecialDiagnoseTaskPrice != nil && *req.SpecialDiagnoseTaskPrice < viper.GetFloat64("pricing.special_diagnose_task_price") {
		return fres.ClientErrResp(fres.StatusClientErr, "专项诊断算力不能低于系统定价")
	}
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
	err = l.DB.Scopes(scopes.WithTenant(l.TenantId)).Model(&pricing).Updates(updates).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新定价失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// TenantPricingInfo 查询租户定价详情
func (l *PricingLogic) TenantPricingInfo() (any, error) {
	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Take(&pricing))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取定价信息失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "定价信息不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: pricing,
	}, nil
}

// SystemPricingInfo 查询系统定价
func (l *PricingLogic) SystemPricingInfo() (any, error) {
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: map[string]any{
			"ai_diagnose_task_price":          viper.GetFloat64("pricing.ai_diagnose_task_price"),
			"seo_diagnose_task_price":         viper.GetFloat64("pricing.seo_diagnose_task_price"),
			"special_diagnose_task_price":     viper.GetFloat64("pricing.special_diagnose_task_price"),
			"ai_diagnose_task_optimize_price": viper.GetFloat64("pricing.ai_diagnose_task_optimize_price"),
			"ai_distillation_extension_price": viper.GetFloat64("pricing.ai_distillation_extension_price"),
			"ai_creation_base_price":          viper.GetFloat64("pricing.ai_creation_base_price"),
			"ai_creation_per_article_price":   viper.GetFloat64("pricing.ai_creation_per_article_price"),
			"site_build_base_price":           viper.GetFloat64("pricing.site_build_base_price"),
			"site_build_extra_page_price":     viper.GetFloat64("pricing.site_build_extra_page_price"),
			"site_build_free_pages":           viper.GetFloat64("pricing.site_build_free_pages"),
			"site_refinement_page_price":      viper.GetFloat64("pricing.site_refinement_page_price"),
		},
	}, nil
}
