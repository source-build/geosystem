package siteanalytics

import (
	"net/netip"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	statistics "sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
)

// SiteAnalyticsEvents 查询站点访问明细
func (l *AnalyticsLogic) SiteAnalyticsEvents(projectID uint, req featurereq.QuerySiteAnalyticsEventsRequest) (any, error) {
	owner, err := l.analyticsProject(projectID)
	if err != nil {
		return analyticsProjectError(err)
	}
	start, end, err := analyticsDateRange(featurereq.QuerySiteAnalyticsRequest{StartDate: req.StartDate, EndDate: req.EndDate})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if req.Page < 1 || req.PageSize < 5 || req.PageSize > 100 || req.Page-1 > int(^uint(0)>>1)/req.PageSize {
		return fres.ClientErrResp(fres.StatusClientErr, "分页参数无效")
	}
	clientIP := strings.TrimSpace(req.ClientIP)
	if clientIP != "" {
		addr, err := netip.ParseAddr(clientIP)
		if err != nil || addr.Zone() != "" {
			return fres.ClientErrResp(fres.StatusClientErr, "请输入有效的来源IP地址")
		}
		clientIP = addr.Unmap().String()
	}
	query := l.PG.Table(statistics.SiteVisitEvent{}.TableName()).
		Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", owner.ProjectID, owner.TenantID, owner.CreatorUserID).
		Where("created_at >= ? AND created_at < ?", start, end.AddDate(0, 0, 1))
	if clientIP != "" {
		query = query.Where("client_ip = CAST(? AS inet)", clientIP)
	}
	var total int64
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).Count(&total).Error); err != nil {
		return analyticsProjectError(err)
	}
	rows := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(query.Select("id, created_at, host(client_ip) AS client_ip, path, host").
		Order("created_at DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		return analyticsProjectError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"start_date": start.Format(time.DateOnly), "end_date": end.Format(time.DateOnly), "timezone": "Asia/Shanghai",
		"page": req.Page, "page_size": req.PageSize, "total": total, "rows": rows,
	}}, nil
}
