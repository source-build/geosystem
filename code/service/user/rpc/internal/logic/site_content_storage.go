package logic

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/models"
)

func (l *CloudFolderLogic) ChargeSiteContentStorage(ctx context.Context, req *userpb.ChargeSiteContentStorageRequest) (*userpb.ChargeSiteBuildStorageResponse, error) {
	prefix := fmt.Sprintf("cloud/%d/site/%d/content/", req.UserId, req.ProjectId)
	if req.UserId == 0 || req.TenantId == "" || req.ProjectId == 0 || req.SizeBytes <= 0 || req.OperationId == "" || len(req.OperationId) > 160 || !strings.HasPrefix(req.StorageKey, prefix) || path.Clean(req.StorageKey) != req.StorageKey {
		return nil, fmt.Errorf("站点内容容量参数无效")
	}
	resp := &userpb.ChargeSiteBuildStorageResponse{Code: 0}
	err := l.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var charge models.SiteContentStorageCharge
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, tenant_id, user_id, project_id, storage_key, size_bytes, status").Where("operation_id = ?", req.OperationId).Take(&charge))
		if err != nil {
			return err
		}
		if result.RowsAffected > 0 {
			if charge.TenantId != req.TenantId || charge.UserId != uint(req.UserId) || charge.ProjectId != uint(req.ProjectId) || charge.StorageKey != req.StorageKey || charge.SizeBytes != req.SizeBytes || charge.Status != "charged" {
				return fmt.Errorf("站点内容容量幂等键冲突或已释放")
			}
			resp.AlreadyCharged = true
		} else {
			charge = models.SiteContentStorageCharge{TenantId: req.TenantId, UserId: uint(req.UserId), ProjectId: uint(req.ProjectId), StorageKey: req.StorageKey, SizeBytes: req.SizeBytes, OperationId: req.OperationId, Status: "charged"}
			if err := fit.HandleGormQueryError(tx.Create(&charge).Error); err != nil {
				return err
			}
			update := tx.Model(&models.UserSetting{}).Scopes(scopes.WithTenant(req.TenantId)).Where("user_id = ? AND cloud_storage_used <= cloud_storage_quota - ?", req.UserId, req.SizeBytes).UpdateColumn("cloud_storage_used", gorm.Expr("cloud_storage_used + ?", req.SizeBytes))
			if err := fit.HandleGormQueryError(update.Error); err != nil {
				return err
			}
			if update.RowsAffected != 1 {
				return fmt.Errorf("用户云空间不足或不存在")
			}
		}
		var setting models.UserSetting
		if err := fit.HandleGormQueryError(tx.Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_used").Where("user_id = ?", req.UserId).Take(&setting).Error); err != nil {
			return err
		}
		resp.Used = setting.CloudStorageUsed
		return nil
	})
	return resp, err
}

func (l *CloudFolderLogic) ReleaseSiteContentStorage(ctx context.Context, req *userpb.ReleaseSiteBuildStorageRequest) (*userpb.ReleaseSiteBuildStorageResponse, error) {
	if req.UserId == 0 || req.TenantId == "" || req.OperationId == "" || len(req.OperationId) > 160 {
		return nil, fmt.Errorf("站点内容容量参数无效")
	}
	resp := &userpb.ReleaseSiteBuildStorageResponse{Code: 0}
	err := l.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var charge models.SiteContentStorageCharge
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, tenant_id, user_id, size_bytes, status").Where("operation_id = ?", req.OperationId).Take(&charge))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 {
			charge = models.SiteContentStorageCharge{TenantId: req.TenantId, UserId: uint(req.UserId), OperationId: req.OperationId, Status: "released"}
			resp.AlreadyReleased = true
			return fit.HandleGormQueryError(tx.Create(&charge).Error)
		}
		if charge.TenantId != req.TenantId || charge.UserId != uint(req.UserId) {
			return fmt.Errorf("站点内容容量无权释放")
		}
		if charge.Status == "released" {
			resp.AlreadyReleased = true
			return nil
		}
		if charge.Status != "charged" {
			return fmt.Errorf("站点内容容量状态异常")
		}
		update := tx.Model(&models.UserSetting{}).Scopes(scopes.WithTenant(req.TenantId)).Where("user_id = ?", req.UserId).UpdateColumn("cloud_storage_used", gorm.Expr("GREATEST(cloud_storage_used - ?, 0)", charge.SizeBytes))
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return fmt.Errorf("用户云空间不存在")
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteContentStorageCharge{}).Where("id = ? AND status = ?", charge.ID, "charged").Update("status", "released").Error)
	})
	return resp, err
}
