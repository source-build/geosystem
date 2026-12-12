package tenantlogic

import (
	"context"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type SubmissionMediaLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
}

// CreateSubmissionMedia 从系统模版批量复制到租户媒体库
func (l *SubmissionMediaLogic) CreateSubmissionMedia(req tenantreq.CreateSubmissionMediaRequest) (any, error) {
	var tpls []models.SubmissionMedia
	if err := fit.HandleGormQueryError(l.PG.Where("id IN ? AND status = 1", req.MediaIDs).Find(&tpls).Error); err != nil {
		flog.Error("query submission_media template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if len(tpls) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "无可复制的媒体")
	}

	var existIDs []uint
	if err := fit.HandleGormQueryError(l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Where("media_id IN ?", req.MediaIDs).Pluck("media_id", &existIDs).Error); err != nil {
		flog.Error("query tenant_submission_media exist failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	existSet := make(map[uint]struct{}, len(existIDs))
	for _, id := range existIDs {
		existSet[id] = struct{}{}
	}

	toAdd := make([]models.TenantSubmissionMedia, 0, len(tpls))
	for _, tpl := range tpls {
		if _, ok := existSet[tpl.ID]; ok {
			continue
		}
		toAdd = append(toAdd, models.TenantSubmissionMedia{
			TenantID:          l.TenantId,
			MediaID:           tpl.ID,
			Name:              tpl.Name,
			LogoURL:           tpl.LogoURL,
			Remark:            tpl.Remark,
			Sort:              tpl.Sort,
			CaseURL:           tpl.CaseURL,
			SiteURL:           tpl.SiteURL,
			SogouPCWeight:     tpl.SogouPCWeight,
			SogouMobileWeight: tpl.SogouMobileWeight,
			So360PCWeight:     tpl.So360PCWeight,
			So360MobileWeight: tpl.So360MobileWeight,
			BingWeight:        tpl.BingWeight,
			IndustryOptionID:  tpl.IndustryOptionID,
			PortalOptionID:    tpl.PortalOptionID,
			RegionOptionID:    tpl.RegionOptionID,
			InclusionOptionID: tpl.InclusionOptionID,
			LinkOptionID:      tpl.LinkOptionID,
			SpeedOptionID:     tpl.SpeedOptionID,
			SpecialOptionID:   tpl.SpecialOptionID,
			AdvancedOptionIDs: tpl.AdvancedOptionIDs,
			PCWeight:          tpl.PCWeight,
			MobileWeight:      tpl.MobileWeight,
			PublishDuration:   tpl.PublishDuration,
			PublishRate:       tpl.PublishRate,
			Power:             tpl.Power,
			Status:            1,
		})
	}
	if len(toAdd) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "所选媒体已添加")
	}

	if err := l.PG.CreateInBatches(&toAdd, 1000).Error; err != nil {
		flog.Error("create tenant_submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "添加失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "添加成功",
		Result: toAdd,
	}, nil
}

// SyncSubmissionMedia 同步系统模版到租户媒体库
func (l *SubmissionMediaLogic) SyncSubmissionMedia() (any, error) {
	var tpls []models.SubmissionMedia
	if err := fit.HandleGormQueryError(l.PG.Where("status = 1").Find(&tpls).Error); err != nil {
		flog.Error("query submission_media template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if len(tpls) == 0 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "无模版可同步",
			Result: fit.H{"added": 0},
		}, nil
	}

	var existIDs []uint
	if err := fit.HandleGormQueryError(l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Pluck("media_id", &existIDs).Error); err != nil {
		flog.Error("query tenant_submission_media exist failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	existSet := make(map[uint]struct{}, len(existIDs))
	for _, id := range existIDs {
		existSet[id] = struct{}{}
	}

	toAdd := make([]models.TenantSubmissionMedia, 0, len(tpls))
	for _, tpl := range tpls {
		if _, ok := existSet[tpl.ID]; ok {
			continue
		}
		toAdd = append(toAdd, models.TenantSubmissionMedia{
			TenantID:          l.TenantId,
			MediaID:           tpl.ID,
			Name:              tpl.Name,
			LogoURL:           tpl.LogoURL,
			Remark:            tpl.Remark,
			Sort:              tpl.Sort,
			CaseURL:           tpl.CaseURL,
			SiteURL:           tpl.SiteURL,
			SogouPCWeight:     tpl.SogouPCWeight,
			SogouMobileWeight: tpl.SogouMobileWeight,
			So360PCWeight:     tpl.So360PCWeight,
			So360MobileWeight: tpl.So360MobileWeight,
			BingWeight:        tpl.BingWeight,
			IndustryOptionID:  tpl.IndustryOptionID,
			PortalOptionID:    tpl.PortalOptionID,
			RegionOptionID:    tpl.RegionOptionID,
			InclusionOptionID: tpl.InclusionOptionID,
			LinkOptionID:      tpl.LinkOptionID,
			SpeedOptionID:     tpl.SpeedOptionID,
			SpecialOptionID:   tpl.SpecialOptionID,
			AdvancedOptionIDs: tpl.AdvancedOptionIDs,
			PCWeight:          tpl.PCWeight,
			MobileWeight:      tpl.MobileWeight,
			PublishDuration:   tpl.PublishDuration,
			PublishRate:       tpl.PublishRate,
			Power:             tpl.Power,
			Status:            0,
		})
	}
	if len(toAdd) == 0 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "已是最新",
			Result: fit.H{"added": 0},
		}, nil
	}

	if err := l.PG.CreateInBatches(&toAdd, 1000).Error; err != nil {
		flog.Error("sync tenant_submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "同步失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "同步成功",
		Result: fit.H{"added": len(toAdd), "rows": toAdd},
	}, nil
}

// EditSubmissionMedia 编辑租户媒体
func (l *SubmissionMediaLogic) EditSubmissionMedia(id uint, req tenantreq.EditSubmissionMediaRequest) (any, error) {
	result := l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Updates(map[string]interface{}{
		"power":               req.Power,
		"remark":              req.Remark,
		"sort":                req.Sort,
		"case_url":            req.CaseURL,
		"site_url":            req.SiteURL,
		"sogou_pc_weight":     req.SogouPCWeight,
		"sogou_mobile_weight": req.SogouMobileWeight,
		"so360_pc_weight":     req.So360PCWeight,
		"so360_mobile_weight": req.So360MobileWeight,
		"bing_weight":         req.BingWeight,
	})
	if result.Error != nil {
		flog.Error("update tenant_submission_media failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// ToggleSubmissionMediaStatus 切换租户媒体状态
func (l *SubmissionMediaLogic) ToggleSubmissionMediaStatus(id uint) (any, error) {
	var media models.TenantSubmissionMedia
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Select("id,status").First(&media))
	if err != nil {
		flog.Error("query tenant_submission_media for toggle failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	newStatus := 1
	if media.Status == 1 {
		newStatus = 0
	}
	result := l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Update("status", newStatus)
	if result.Error != nil {
		flog.Error("toggle tenant_submission_media status failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "切换成功",
		Result: fit.H{"status": newStatus},
	}, nil
}

// BatchUpdateSubmissionMediaStatus 批量更新租户媒体上下架状态
func (l *SubmissionMediaLogic) BatchUpdateSubmissionMediaStatus(req tenantreq.BatchUpdateSubmissionMediaStatusRequest) (any, error) {
	result := l.PG.Model(&models.TenantSubmissionMedia{}).
		Scopes(scopes.WithTenant(l.TenantId)).
		Where("id IN ?", req.IDs).
		Update("status", req.Status)
	if result.Error != nil {
		flog.Error("batch update tenant_submission_media status failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: fit.H{"updated": result.RowsAffected},
	}, nil
}

// DeleteSubmissionMedia 删除租户媒体
func (l *SubmissionMediaLogic) DeleteSubmissionMedia(id uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Delete(&models.TenantSubmissionMedia{})
	if result.Error != nil {
		flog.Error("delete tenant_submission_media failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// GetSubmissionMedia 获取租户媒体详情
func (l *SubmissionMediaLogic) GetSubmissionMedia(id uint) (any, error) {
	var media models.TenantSubmissionMedia
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).First(&media))
	if err != nil {
		flog.Error("query tenant_submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: media,
	}, nil
}

// SubmissionMediaList 查询租户媒体列表
func (l *SubmissionMediaLogic) SubmissionMediaList(req tenantreq.QuerySubmissionMediaListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId))
		if req.Name != "" {
			q = q.Where("name ILIKE ?", "%"+req.Name+"%")
		}
		if req.IndustryOptionID > 0 {
			q = q.Where("industry_option_id = ?", req.IndustryOptionID)
		}
		if req.PortalOptionID > 0 {
			q = q.Where("portal_option_id = ?", req.PortalOptionID)
		}
		if req.RegionOptionID > 0 {
			q = q.Where("region_option_id = ?", req.RegionOptionID)
		}
		if req.InclusionOptionID > 0 {
			q = q.Where("inclusion_option_id = ?", req.InclusionOptionID)
		}
		if req.LinkOptionID > 0 {
			q = q.Where("link_option_id = ?", req.LinkOptionID)
		}
		if req.SpeedOptionID > 0 {
			q = q.Where("speed_option_id = ?", req.SpeedOptionID)
		}
		if req.SpecialOptionID > 0 {
			q = q.Where("special_option_id = ?", req.SpecialOptionID)
		}
		if req.Status != nil {
			q = q.Where("status = ?", *req.Status)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count tenant_submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.TenantSubmissionMedia
	if err := fit.HandleGormQueryError(buildQuery().Order("sort DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query tenant_submission_media list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// SubmissionMediaTemplateList 查询系统模版媒体列表
func (l *SubmissionMediaLogic) SubmissionMediaTemplateList(req tenantreq.QuerySubmissionMediaListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.SubmissionMedia{}).Where("status = 1")
		if req.Name != "" {
			q = q.Where("name ILIKE ?", "%"+req.Name+"%")
		}
		if req.IndustryOptionID > 0 {
			q = q.Where("industry_option_id = ?", req.IndustryOptionID)
		}
		if req.PortalOptionID > 0 {
			q = q.Where("portal_option_id = ?", req.PortalOptionID)
		}
		if req.RegionOptionID > 0 {
			q = q.Where("region_option_id = ?", req.RegionOptionID)
		}
		if req.InclusionOptionID > 0 {
			q = q.Where("inclusion_option_id = ?", req.InclusionOptionID)
		}
		if req.LinkOptionID > 0 {
			q = q.Where("link_option_id = ?", req.LinkOptionID)
		}
		if req.SpeedOptionID > 0 {
			q = q.Where("speed_option_id = ?", req.SpeedOptionID)
		}
		if req.SpecialOptionID > 0 {
			q = q.Where("special_option_id = ?", req.SpecialOptionID)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count submission_media template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.SubmissionMedia
	if err := fit.HandleGormQueryError(buildQuery().Order("sort DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query submission_media template list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}
