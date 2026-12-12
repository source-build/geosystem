package dashboard

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
)

type OverviewLogic struct {
	PG         *gorm.DB
	Ctx        context.Context
	TenantId   string
	UserId     uint
	PlatformId string
}

// Overview 查询业务仪表盘
func (l *OverviewLogic) Overview(days int) (any, error) {
	scope, err := dashboardscope.Resolve(l.Ctx, l.TenantId, l.UserId, l.PlatformId)
	if err != nil {
		if errors.Is(err, dashboardscope.ErrIdentity) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询仪表盘权限失败", err)
	}
	period, err := dashboardscope.NewPeriod(days)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	diagnosisState := fmt.Sprintf("CASE WHEN status = %d THEN 'succeeded' WHEN status = %d THEN 'failed' WHEN status = %d THEN 'cancelled' ELSE 'running' END", bizstatus.AIDiagnoseTaskCompleted, bizstatus.AIDiagnoseTaskFailed, bizstatus.AIDiagnoseTaskCancelled)
	publishState := fmt.Sprintf("CASE WHEN status = %d THEN 'succeeded' WHEN status = %d THEN 'cancelled' ELSE 'running' END", bizstatus.SmartPublishTaskStatusCompleted, bizstatus.SmartPublishTaskStatusTerminated)
	diagnosisQuery := scope.Apply(l.PG.Model(&models.AIDiagnoseTask{}), "user_id").Where("created_at >= ? AND created_at < ?", period.Start, period.End)
	publishQuery := scope.Apply(l.PG.Model(&models.SmartPublishTask{}), "user_id").Where("created_at >= ? AND created_at < ?", period.Start, period.End)
	diagnosis, err := taskSummary(diagnosisQuery, period, "diagnosis", "品牌诊断", diagnosisState)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询诊断统计失败", err)
	}
	publish, err := taskSummary(publishQuery, period, "smart_publish", "智能发布", publishState)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询发布统计失败", err)
	}
	visibility := l.diagnosisVisibility(scope, period)
	activity, err := l.geoActivity(scope, diagnosisState, publishState)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询业务活动日历失败", err)
	}
	var recent []map[string]any
	if err := fit.HandleGormQueryError(diagnosisQuery.Session(&gorm.Session{}).
		Select("id, name AS title, 'diagnosis' AS kind, " + diagnosisState + " AS dashboard_status, created_at").
		Order("created_at DESC, id DESC").Limit(6).Find(&recent).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询最近诊断失败", err)
	}
	if recent == nil {
		recent = []map[string]any{}
	}
	for _, item := range recent {
		item["status"] = text(item["dashboard_status"])
		delete(item, "dashboard_status")
	}
	result := fit.H{
		"dates":  period.Dates,
		"tasks":  []fit.H{diagnosis, publish},
		"recent": recent,
	}
	if visibility != nil {
		result["diagnosis"] = visibility
	}
	if activity != nil {
		result["activity"] = activity
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: result}, nil
}

func (l *OverviewLogic) geoActivity(scope dashboardscope.Scope, diagnosisState, publishState string) ([]fit.H, error) {
	period, err := dashboardscope.NewPeriod(90)
	if err != nil {
		return nil, err
	}
	diagnosis, err := taskSummary(scope.Apply(l.PG.Model(&models.AIDiagnoseTask{}), "user_id").
		Where("created_at >= ? AND created_at < ?", period.Start, period.End), period, "diagnosis", "品牌诊断", diagnosisState)
	if err != nil {
		return nil, err
	}
	publish, err := taskSummary(scope.Apply(l.PG.Model(&models.SmartPublishTask{}), "user_id").
		Where("created_at >= ? AND created_at < ?", period.Start, period.End), period, "smart_publish", "智能发布", publishState)
	if err != nil {
		return nil, err
	}
	totals := map[string]int64{}
	for _, summary := range []fit.H{diagnosis, publish} {
		trend, _ := summary["trend"].([]fit.H)
		for _, point := range trend {
			date, _ := point["date"].(string)
			totals[date] += point["value"].(int64)
		}
	}
	activity := make([]fit.H, 0, len(period.Dates))
	for _, date := range period.Dates {
		activity = append(activity, fit.H{"date": date, "value": totals[date]})
	}
	return activity, nil
}

func taskSummary(query *gorm.DB, period dashboardscope.Period, key, label, state string) (fit.H, error) {
	_, offset := period.Start.Zone()
	day := fmt.Sprintf("TO_CHAR(created_at AT TIME ZONE INTERVAL '%d seconds', 'YYYY-MM-DD')", offset)
	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select(day + " AS date, " + state + " AS state, COUNT(*) AS value").
		Group(day).Group(state).Find(&rows).Error); err != nil {
		return nil, err
	}
	states := map[string]int64{"running": 0, "succeeded": 0, "failed": 0, "cancelled": 0}
	counts := make(map[string]int64, period.Days)
	var total int64
	for _, row := range rows {
		value, err := strconv.ParseInt(text(row["value"]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析任务统计失败: %w", err)
		}
		states[text(row["state"])] += value
		counts[text(row["date"])] += value
		total += value
	}
	trend := make([]fit.H, 0, len(period.Dates))
	for _, date := range period.Dates {
		trend = append(trend, fit.H{"date": date, "value": counts[date]})
	}
	return fit.H{"key": key, "label": label, "total": total, "states": states, "trend": trend}, nil
}

func text(value any) string {
	switch v := value.(type) {
	case []byte:
		return string(v)
	case time.Time:
		return v.Format("2006-01-02")
	default:
		return fmt.Sprint(value)
	}
}
