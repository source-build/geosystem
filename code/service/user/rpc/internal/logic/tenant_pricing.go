package logic

import (
	"context"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type TenantPricingLogic struct {
	userpb.UnimplementedTenantPricingServer
	svcCtx *svc.ServiceContext
}

func NewTenantPricingLogic(svcCtx *svc.ServiceContext) *TenantPricingLogic {
	return &TenantPricingLogic{svcCtx: svcCtx}
}

func (t *TenantPricingLogic) GetTenantPricing(ctx context.Context, req *userpb.GetTenantPricingRequest) (*userpb.GetTenantPricingResponse, error) {
	if req.TenantId == "" {
		return nil, errors.New("租户id不能为空")
	}
	if req.Key == "" {
		return nil, errors.New("定价key不能为空")
	}

	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Where("tenant_id = ?", req.TenantId).Take(&pricing))
	if err != nil {
		flog.Error("[rpc] query tenant pricing failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户定价不存在")
	}

	val, ok := getPricingFieldValue(&pricing, req.Key)
	if !ok {
		return &userpb.GetTenantPricingResponse{Code: fres.StatusOK, Exists: false}, nil
	}

	return &userpb.GetTenantPricingResponse{
		Code:   fres.StatusOK,
		Value:  val,
		Exists: true,
	}, nil
}

func (t *TenantPricingLogic) GetAllTenantPricing(ctx context.Context, req *userpb.GetAllTenantPricingRequest) (*userpb.GetAllTenantPricingResponse, error) {
	if req.TenantId == "" {
		return nil, errors.New("租户id不能为空")
	}

	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Where("tenant_id = ?", req.TenantId).Take(&pricing))
	if err != nil {
		flog.Error("[rpc] query tenant pricing failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户定价不存在")
	}

	return &userpb.GetAllTenantPricingResponse{
		Code: fres.StatusOK,
		Items: []*userpb.TenantPricingItem{
			{Key: "ai_diagnose_task_price", Value: pricing.AiDiagnoseTaskPrice},
			{Key: "seo_diagnose_task_price", Value: pricing.SeoDiagnoseTaskPrice},
			{Key: "special_diagnose_task_price", Value: pricing.SpecialDiagnoseTaskPrice},
			{Key: "ai_diagnose_task_optimize_price", Value: pricing.AiDiagnoseTaskOptimizePrice},
			{Key: "ai_distillation_extension_price", Value: pricing.AiDistillationExtensionPrice},
			{Key: "ai_creation_base_price", Value: pricing.AiCreationBasePrice},
			{Key: "ai_creation_per_article_price", Value: pricing.AiCreationPerArticlePrice},
			{Key: "site_refinement_page_price", Value: pricing.SiteRefinementPagePrice},
		},
	}, nil
}

func (t *TenantPricingLogic) GetTenantPricingBatch(ctx context.Context, req *userpb.GetTenantPricingBatchRequest) (*userpb.GetTenantPricingBatchResponse, error) {
	if req.TenantId == "" {
		return nil, errors.New("租户id不能为空")
	}

	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Where("tenant_id = ?", req.TenantId).Take(&pricing))
	if err != nil {
		flog.Error("[rpc] query tenant pricing failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户定价不存在")
	}

	values := make(map[string]float64, len(req.Keys))
	for _, key := range req.Keys {
		if v, ok := getPricingFieldValue(&pricing, key); ok {
			values[key] = v
		}
	}

	return &userpb.GetTenantPricingBatchResponse{
		Code:   fres.StatusOK,
		Values: values,
	}, nil
}

func getPricingFieldValue(p *models.TenantPricing, key string) (float64, bool) {
	switch key {
	case "seo_diagnose_task_price":
		return p.SeoDiagnoseTaskPrice, true
	case "special_diagnose_task_price":
		return p.SpecialDiagnoseTaskPrice, true
	case "ai_diagnose_task_price":
		return p.AiDiagnoseTaskPrice, true
	case "ai_diagnose_task_optimize_price":
		return p.AiDiagnoseTaskOptimizePrice, true
	case "ai_distillation_extension_price":
		return p.AiDistillationExtensionPrice, true
	case "ai_creation_base_price":
		return p.AiCreationBasePrice, true
	case "ai_creation_per_article_price":
		return p.AiCreationPerArticlePrice, true
	case "site_build_base_price":
		return p.SiteBuildBasePrice, true
	case "site_build_extra_page_price":
		return p.SiteBuildExtraPagePrice, true
	case "site_build_free_pages":
		return p.SiteBuildFreePages, true
	case "site_refinement_page_price":
		return p.SiteRefinementPagePrice, true
	default:
		return 0, false
	}
}
