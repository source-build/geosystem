package siteanalytics

import (
	"errors"
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	statistics "sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizcode"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
)

var errAnalyticsProjectMissing = errors.New("站点项目不存在")

func analyticsProjectError(err error) (any, error) {
	if errors.Is(err, errAnalyticsIdentity) {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if errors.Is(err, errAnalyticsProjectMissing) {
		return fres.ClientErrResp(bizcode.RecordNotFound, err.Error())
	}
	return fres.InternalErrResp(fres.StatusInternalErr, "查询访问统计失败", err)
}

func analyticsDateRange(req featurereq.QuerySiteAnalyticsRequest) (time.Time, time.Time, error) {
	zone := time.FixedZone("Asia/Shanghai", 8*60*60)
	today, _ := time.ParseInLocation(time.DateOnly, statistics.Day(time.Now()), zone)
	end := today
	var err error
	if req.EndDate != "" {
		end, err = time.ParseInLocation(time.DateOnly, req.EndDate, zone)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("结束日期格式错误")
		}
	}
	start := end.AddDate(0, 0, -6)
	if req.StartDate != "" {
		start, err = time.ParseInLocation(time.DateOnly, req.StartDate, zone)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("开始日期格式错误")
		}
	}
	if start.After(end) || end.After(today) || start.Before(today.AddDate(0, 0, -89)) {
		return time.Time{}, time.Time{}, fmt.Errorf("查询范围须在最近90天内，且开始日期不得晚于结束日期")
	}
	return start, end, nil
}

func analyticsLimit(req featurereq.QuerySiteAnalyticsRequest) int {
	if req.Limit <= 0 {
		return 20
	}
	if req.Limit > 100 {
		return 100
	}
	return req.Limit
}

func (l *AnalyticsLogic) analyticsQuery(table string, owner statistics.Owner, start, end string) *gorm.DB {
	return l.PG.Table(table).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ? AND date BETWEEN ? AND ?", owner.ProjectID, owner.TenantID, owner.CreatorUserID, start, end)
}

func (l *AnalyticsLogic) analyticsTotals(owner statistics.Owner, start, end string) (fit.H, error) {
	var visits []map[string]any
	if err := fit.HandleGormQueryError(l.analyticsQuery(statistics.SiteVisitDaily{}.TableName(), owner, start, end).
		Select("COALESCE(SUM(pv), 0)::bigint AS pv").Where("dimension = ? AND value = ?", "total", "").Find(&visits).Error); err != nil {
		return nil, err
	}
	var visitors []map[string]any
	if err := fit.HandleGormQueryError(l.analyticsQuery(statistics.SiteVisitDailyVisitor{}.TableName(), owner, start, end).
		Select("COUNT(DISTINCT visitor_hash) AS uv").Where("dimension = ? AND value = ?", "total", "").Find(&visitors).Error); err != nil {
		return nil, err
	}
	result := fit.H{"pv": int64(0), "uv": int64(0)}
	if len(visits) > 0 {
		result["pv"] = visits[0]["pv"]
	}
	if len(visitors) > 0 {
		result["uv"] = visitors[0]["uv"]
	}
	return result, nil
}

// SiteAnalyticsOverview 查询访问统计概览
func (l *AnalyticsLogic) SiteAnalyticsOverview(projectID uint, req featurereq.QuerySiteAnalyticsRequest) (any, error) {
	owner, err := l.analyticsProject(projectID)
	if err != nil {
		return analyticsProjectError(err)
	}
	start, end, err := analyticsDateRange(req)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	zone := time.FixedZone("Asia/Shanghai", 8*60*60)
	now := time.Now().In(zone)
	today := statistics.Day(now)
	yesterday := statistics.Day(now.AddDate(0, 0, -1))
	current, err := l.analyticsTotals(owner, start.Format(time.DateOnly), end.Format(time.DateOnly))
	if err != nil {
		return analyticsProjectError(err)
	}
	todayTotals, err := l.analyticsTotals(owner, today, today)
	if err != nil {
		return analyticsProjectError(err)
	}
	yesterdayTotals, err := l.analyticsTotals(owner, yesterday, yesterday)
	if err != nil {
		return analyticsProjectError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"start_date": start.Format(time.DateOnly), "end_date": end.Format(time.DateOnly), "timezone": "Asia/Shanghai",
		"range": current, "today": todayTotals, "yesterday": yesterdayTotals,
	}}, nil
}

// SiteAnalyticsTrend 查询访问统计趋势
func (l *AnalyticsLogic) SiteAnalyticsTrend(projectID uint, req featurereq.QuerySiteAnalyticsRequest) (any, error) {
	owner, err := l.analyticsProject(projectID)
	if err != nil {
		return analyticsProjectError(err)
	}
	start, end, err := analyticsDateRange(req)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	startDate, endDate := start.Format(time.DateOnly), end.Format(time.DateOnly)
	pvQuery := l.analyticsQuery(statistics.SiteVisitDaily{}.TableName(), owner, startDate, endDate).
		Select("date, SUM(pv)::bigint AS pv").Where("dimension = ? AND value = ?", "total", "").Group("date")
	uvQuery := l.analyticsQuery(statistics.SiteVisitDailyVisitor{}.TableName(), owner, startDate, endDate).
		Select("date, COUNT(DISTINCT visitor_hash) AS uv").Where("dimension = ? AND value = ?", "total", "").Group("date")
	var values []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table("(?) AS visits", pvQuery).
		Select("visits.date::text AS date, visits.pv, COALESCE(visitors.uv, 0)::bigint AS uv").
		Joins("LEFT JOIN (?) AS visitors ON visitors.date = visits.date", uvQuery).Order("visits.date ASC").Find(&values).Error); err != nil {
		return analyticsProjectError(err)
	}
	byDate := make(map[string]map[string]any, len(values))
	for _, value := range values {
		byDate[fmt.Sprint(value["date"])] = value
	}
	rows := make([]map[string]any, 0, 90)
	for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
		key := date.Format(time.DateOnly)
		if value, exists := byDate[key]; exists {
			rows = append(rows, value)
		} else {
			rows = append(rows, map[string]any{"date": key, "pv": int64(0), "uv": int64(0)})
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"start_date": startDate, "end_date": endDate, "timezone": "Asia/Shanghai", "rows": rows}}, nil
}

// SiteAnalyticsBreakdown 查询访问统计分布
func (l *AnalyticsLogic) SiteAnalyticsBreakdown(projectID uint, req featurereq.QuerySiteAnalyticsRequest) (any, error) {
	owner, err := l.analyticsProject(projectID)
	if err != nil {
		return analyticsProjectError(err)
	}
	start, end, err := analyticsDateRange(req)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	validDimension := false
	for _, dimension := range []string{"page", "referrer", "source", "medium", "campaign", "device", "host"} {
		if req.Dimension == dimension {
			validDimension = true
			break
		}
	}
	if !validDimension {
		return fres.ClientErrResp(fres.StatusClientErr, "请选择有效的统计维度")
	}
	startDate, endDate := start.Format(time.DateOnly), end.Format(time.DateOnly)
	pvQuery := l.analyticsQuery(statistics.SiteVisitDaily{}.TableName(), owner, startDate, endDate).
		Select("value, SUM(pv)::bigint AS pv").Where("dimension = ?", req.Dimension).Group("value")
	uvQuery := l.analyticsQuery(statistics.SiteVisitDailyVisitor{}.TableName(), owner, startDate, endDate).
		Select("value, COUNT(DISTINCT visitor_hash) AS uv").Where("dimension = ?", req.Dimension).Group("value")
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Table("(?) AS visits", pvQuery).
		Select("visits.value, visits.pv, COALESCE(visitors.uv, 0)::bigint AS uv").
		Joins("LEFT JOIN (?) AS visitors ON visitors.value = visits.value", uvQuery).
		Order("visits.pv DESC, visits.value ASC").Limit(analyticsLimit(req)).Find(&rows).Error); err != nil {
		return analyticsProjectError(err)
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"start_date": startDate, "end_date": endDate, "timezone": "Asia/Shanghai", "dimension": req.Dimension, "limit": analyticsLimit(req), "rows": rows,
	}}, nil
}

// SiteAnalyticsQuality 查询站点请求质量
func (l *AnalyticsLogic) SiteAnalyticsQuality(projectID uint, req featurereq.QuerySiteAnalyticsRequest) (any, error) {
	owner, err := l.analyticsProject(projectID)
	if err != nil {
		return analyticsProjectError(err)
	}
	start, end, err := analyticsDateRange(req)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	startDate, endDate := start.Format(time.DateOnly), end.Format(time.DateOnly)
	columns := "COALESCE(SUM(requests), 0)::bigint AS requests, COALESCE(SUM(not_found), 0)::bigint AS not_found, COALESCE(SUM(server_errors), 0)::bigint AS server_errors, COALESCE(SUM(duration_ms), 0)::bigint AS duration_ms, COALESCE(MAX(max_duration_ms), 0)::bigint AS max_duration_ms, COALESCE(ROUND(SUM(duration_ms)::numeric / NULLIF(SUM(requests), 0), 2), 0)::double precision AS avg_duration_ms"
	var totals []map[string]any
	if err := fit.HandleGormQueryError(l.analyticsQuery(statistics.SiteRequestDaily{}.TableName(), owner, startDate, endDate).
		Select(columns).Find(&totals).Error); err != nil {
		return analyticsProjectError(err)
	}
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.analyticsQuery(statistics.SiteRequestDaily{}.TableName(), owner, startDate, endDate).
		Select("path, " + columns).Group("path").Order("requests DESC, path ASC").Limit(analyticsLimit(req)).Find(&rows).Error); err != nil {
		return analyticsProjectError(err)
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	var summary map[string]any
	if len(totals) > 0 {
		summary = totals[0]
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"start_date": startDate, "end_date": endDate, "timezone": "Asia/Shanghai", "summary": summary, "limit": analyticsLimit(req), "rows": rows,
	}}, nil
}
