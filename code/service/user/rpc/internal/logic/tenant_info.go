package logic

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type TenantInfoLogic struct {
	userpb.UnimplementedTenantInfoServer
	svcCtx *svc.ServiceContext
}

func NewTenantInfoLogic(svcCtx *svc.ServiceContext) *TenantInfoLogic {
	return &TenantInfoLogic{svcCtx: svcCtx}
}

func (t *TenantInfoLogic) ListNotificationTenants(ctx context.Context, _ *userpb.ListNotificationTenantsRequest) (*userpb.ListNotificationTenantsResponse, error) {
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(t.svcCtx.DB.WithContext(ctx).Model(&models.Tenant{}).
		Select("tenant_id, tenant_name").Where("status <> ?", 3).Order("id ASC").Find(&rows).Error); err != nil {
		return nil, err
	}
	tenants := make([]*userpb.NotificationTenant, 0, len(rows))
	for _, row := range rows {
		tenantID, _ := row["tenant_id"].(string)
		tenantName, _ := row["tenant_name"].(string)
		if tenantID == "" {
			return nil, errors.New("通知租户编号为空")
		}
		tenants = append(tenants, &userpb.NotificationTenant{TenantId: tenantID, TenantName: tenantName})
	}
	return &userpb.ListNotificationTenantsResponse{Tenants: tenants}, nil
}

func (t *TenantInfoLogic) BatchGetTenantInfo(ctx context.Context, req *userpb.BatchGetTenantInfoRequest) (*userpb.TenantInfoByteResponse, error) {
	if len(req.TenantIds) == 0 {
		return nil, errors.New("租户id列表不能为空")
	}

	tx := t.svcCtx.DB.WithContext(ctx)
	if req.Fields != "" {
		tx = tx.Select(req.Fields)
	}

	var tenants []models.Tenant
	if err := fit.HandleGormQueryError(tx.Where("tenant_id IN ?", req.TenantIds).Find(&tenants).Error); err != nil {
		flog.Error("[rpc] batch query tenants failed", zap.Error(err))
		return nil, err
	}

	resultJson, err := json.Marshal(&tenants)
	if err != nil {
		return nil, err
	}

	return &userpb.TenantInfoByteResponse{Result: resultJson}, nil
}
