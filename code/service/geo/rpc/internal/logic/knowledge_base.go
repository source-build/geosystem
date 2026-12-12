package logic

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/geo/rpc/internal/svc"
	"sourcebuild.cn/code/microservices/internal/pb/geopb"
)

// KnowledgeBaseLogic 企业知识库 RPC 服务。
type KnowledgeBaseLogic struct {
	geopb.UnimplementedKnowledgeBaseServer                     // 保留未实现 RPC 方法的默认行为。
	svcCtx                                 *svc.ServiceContext // GEO RPC 服务依赖。
}

// NewKnowledgeBaseLogic 注入企业知识库 RPC 服务依赖。
func NewKnowledgeBaseLogic(svcCtx *svc.ServiceContext) *KnowledgeBaseLogic {
	return &KnowledgeBaseLogic{svcCtx: svcCtx}
}

func (l *KnowledgeBaseLogic) GetKnowledgeSnapshot(ctx context.Context, req *geopb.GetKnowledgeSnapshotRequest) (*geopb.GetKnowledgeSnapshotResponse, error) {
	if req.KnowledgeBaseId == 0 || req.TenantId == "" || req.UserId == 0 {
		return nil, fmt.Errorf("知识库请求参数不完整")
	}
	var knowledge models.KnowledgeBase
	tx, err := fit.HandleGormQueryErrorFromTx(
		l.svcCtx.PG.WithContext(ctx).
			Select("id, name, company_name, brand_name, brand_keywords, modules").
			Where("id = ? AND tenant_id = ? AND user_id = ?", req.KnowledgeBaseId, req.TenantId, req.UserId).
			First(&knowledge),
	)
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, fmt.Errorf("企业知识库不存在")
	}
	resp := &geopb.GetKnowledgeSnapshotResponse{
		Code:            fres.StatusOK,
		KnowledgeBaseId: uint64(knowledge.ID),
		Name:            knowledge.Name,
		CompanyName:     knowledge.CompanyName,
		BrandName:       knowledge.BrandName,
		BrandKeywords:   knowledge.BrandKeywords,
	}
	modules, err := knowledgemodules.Decode(knowledge.Modules)
	if err != nil {
		return nil, err
	}
	facts := knowledgemodules.Project(modules, knowledge.CompanyName, knowledge.BrandName)
	resp.ProductService = facts["product_service"]
	resp.ProductFeatures = facts["product_features"]
	resp.BrandStory = facts["brand_story"]
	resp.UserPainPoints = facts["user_pain_points"]
	resp.TrustEndorsement = facts["trust_endorsement"]
	resp.CustomerCases = facts["customer_cases"]
	resp.OtherInfo = facts["other_info"]
	if intro := facts["brand_intro"]; intro != "" {
		resp.OtherInfo = intro
		if custom := facts["other_info"]; custom != "" {
			resp.OtherInfo += "\n\n" + custom
		}
	}
	return resp, nil
}
