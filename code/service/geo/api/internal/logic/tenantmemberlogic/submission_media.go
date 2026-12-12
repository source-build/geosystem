package tenantmemberlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type SubmissionMediaLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// SubmissionMediaList 查询本租户投稿媒体列表
func (l *SubmissionMediaLogic) SubmissionMediaList(req tenantmemberreq.QuerySubmissionMediaListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Where("status = 1")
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
