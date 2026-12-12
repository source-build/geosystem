package adminlogic

import (
	"encoding/json"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/adminreq"
	"sourcebuild.cn/code/microservices/geo/models"
)

type SubmissionMediaLogic struct {
	PG  *gorm.DB
	Svc *svc.ServiceContext
}

func marshalAdvanced(ids []uint) string {
	if len(ids) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

// CreateSubmissionMedia 新增投稿媒体
func (l *SubmissionMediaLogic) CreateSubmissionMedia(req adminreq.CreateSubmissionMediaRequest) (any, error) {
	var nameCount int64
	if err := l.PG.Model(&models.SubmissionMedia{}).Where("name = ?", req.Name).Count(&nameCount).Error; err != nil {
		flog.Error("count submission_media by name failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if nameCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体名称已存在")
	}

	media := models.SubmissionMedia{
		Name:              req.Name,
		LogoURL:           req.LogoURL,
		Remark:            req.Remark,
		Sort:              req.Sort,
		CaseURL:           req.CaseURL,
		SiteURL:           req.SiteURL,
		SogouPCWeight:     req.SogouPCWeight,
		SogouMobileWeight: req.SogouMobileWeight,
		So360PCWeight:     req.So360PCWeight,
		So360MobileWeight: req.So360MobileWeight,
		BingWeight:        req.BingWeight,
		IndustryOptionID:  req.IndustryOptionID,
		PortalOptionID:    req.PortalOptionID,
		RegionOptionID:    req.RegionOptionID,
		InclusionOptionID: req.InclusionOptionID,
		LinkOptionID:      req.LinkOptionID,
		SpeedOptionID:     req.SpeedOptionID,
		SpecialOptionID:   req.SpecialOptionID,
		AdvancedOptionIDs: marshalAdvanced(req.AdvancedOptionIDs),
		PCWeight:          req.PCWeight,
		MobileWeight:      req.MobileWeight,
		PublishDuration:   req.PublishDuration,
		PublishRate:       req.PublishRate,
		Power:             req.Power,
		Status:            0,
	}

	if err := l.PG.Create(&media).Error; err != nil {
		flog.Error("create submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: media,
	}, nil
}

// EditSubmissionMedia 编辑投稿媒体
func (l *SubmissionMediaLogic) EditSubmissionMedia(id uint, req adminreq.EditSubmissionMediaRequest) (any, error) {
	var nameCount int64
	if err := l.PG.Model(&models.SubmissionMedia{}).Where("name = ? AND id <> ?", req.Name, id).Count(&nameCount).Error; err != nil {
		flog.Error("count submission_media by name failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if nameCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体名称已存在")
	}

	result := l.PG.Model(&models.SubmissionMedia{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":                req.Name,
		"logo_url":            req.LogoURL,
		"remark":              req.Remark,
		"sort":                req.Sort,
		"case_url":            req.CaseURL,
		"site_url":            req.SiteURL,
		"sogou_pc_weight":     req.SogouPCWeight,
		"sogou_mobile_weight": req.SogouMobileWeight,
		"so360_pc_weight":     req.So360PCWeight,
		"so360_mobile_weight": req.So360MobileWeight,
		"bing_weight":         req.BingWeight,
		"industry_option_id":  req.IndustryOptionID,
		"portal_option_id":    req.PortalOptionID,
		"region_option_id":    req.RegionOptionID,
		"inclusion_option_id": req.InclusionOptionID,
		"link_option_id":      req.LinkOptionID,
		"speed_option_id":     req.SpeedOptionID,
		"special_option_id":   req.SpecialOptionID,
		"advanced_option_ids": marshalAdvanced(req.AdvancedOptionIDs),
		"pc_weight":           req.PCWeight,
		"mobile_weight":       req.MobileWeight,
		"publish_duration":    req.PublishDuration,
		"publish_rate":        req.PublishRate,
		"power":               req.Power,
	})
	if result.Error != nil {
		flog.Error("update submission_media failed", zap.Error(result.Error))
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

// ToggleSubmissionMediaStatus 切换投稿媒体状态
func (l *SubmissionMediaLogic) ToggleSubmissionMediaStatus(id uint) (any, error) {
	var media models.SubmissionMedia
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).Select("id,status").First(&media))
	if err != nil {
		flog.Error("query submission_media for toggle failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在")
	}

	newStatus := 1
	if media.Status == 1 {
		newStatus = 0
	}
	result := l.PG.Model(&models.SubmissionMedia{}).Where("id = ?", id).Update("status", newStatus)
	if result.Error != nil {
		flog.Error("toggle submission_media status failed", zap.Error(result.Error))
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

// BatchUpdateSubmissionMediaStatus 批量更新投稿媒体上下架状态
func (l *SubmissionMediaLogic) BatchUpdateSubmissionMediaStatus(req adminreq.BatchUpdateSubmissionMediaStatusRequest) (any, error) {
	result := l.PG.Model(&models.SubmissionMedia{}).Where("id IN ?", req.IDs).Update("status", req.Status)
	if result.Error != nil {
		flog.Error("batch update submission_media status failed", zap.Error(result.Error))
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

// DeleteSubmissionMedia 删除投稿媒体
func (l *SubmissionMediaLogic) DeleteSubmissionMedia(id uint) (any, error) {
	result := l.PG.Unscoped().Where("id = ?", id).Delete(&models.SubmissionMedia{})
	if result.Error != nil {
		flog.Error("delete submission_media failed", zap.Error(result.Error))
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

// GetSubmissionMedia 获取投稿媒体详情
func (l *SubmissionMediaLogic) GetSubmissionMedia(id uint) (any, error) {
	var media models.SubmissionMedia
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&media))
	if err != nil {
		flog.Error("query submission_media failed", zap.Error(err))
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

// SubmissionMediaList 查询投稿媒体列表
func (l *SubmissionMediaLogic) SubmissionMediaList(req adminreq.QuerySubmissionMediaListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.SubmissionMedia{})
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
		flog.Error("count submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.SubmissionMedia
	if err := fit.HandleGormQueryError(buildQuery().Order("sort DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query submission_media list failed", zap.Error(err))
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

// CheckSubmissionMediaName 检查媒体名称是否存在
func (l *SubmissionMediaLogic) CheckSubmissionMediaName(name string) (any, error) {
	var count int64
	if err := l.PG.Model(&models.SubmissionMedia{}).Where("name = ?", name).Count(&count).Error; err != nil {
		flog.Error("count submission_media by name failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"exists": count > 0,
		},
	}, nil
}
