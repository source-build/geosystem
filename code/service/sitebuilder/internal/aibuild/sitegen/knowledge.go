package sitegen

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/geopb"
)

func LoadKnowledgeSnapshot(ctx context.Context, knowledgeBaseID uint, tenantID string, userID uint) (KnowledgeSnapshot, error) {
	if knowledgeBaseID == 0 {
		return KnowledgeSnapshot{}, nil
	}
	conn, err := frpc.NewClient("geo")
	if err != nil {
		return KnowledgeSnapshot{}, err
	}
	resp, err := geopb.NewKnowledgeBaseClient(conn).GetKnowledgeSnapshot(ctx, &geopb.GetKnowledgeSnapshotRequest{
		KnowledgeBaseId: uint64(knowledgeBaseID), TenantId: tenantID, UserId: uint64(userID),
	})
	if err != nil {
		return KnowledgeSnapshot{}, err
	}
	if resp.Code != fres.StatusOK {
		return KnowledgeSnapshot{}, fmt.Errorf("获取企业知识库快照失败 code=%d", resp.Code)
	}
	return KnowledgeSnapshot{
		KnowledgeBaseID: uint(resp.KnowledgeBaseId), Name: resp.Name, CompanyName: resp.CompanyName,
		BrandName: resp.BrandName, BrandKeywords: resp.BrandKeywords, ProductService: resp.ProductService,
		ProductFeatures: resp.ProductFeatures, BrandStory: resp.BrandStory, UserPainPoints: resp.UserPainPoints,
		TrustEndorsement: resp.TrustEndorsement, CustomerCases: resp.CustomerCases, OtherInfo: resp.OtherInfo,
	}, nil
}
