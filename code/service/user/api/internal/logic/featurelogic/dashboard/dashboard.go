package dashboard

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
	"sourcebuild.cn/code/microservices/user/api/internal/types/featurereq"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type DashboardLogic struct {
	DB         *gorm.DB
	Ctx        context.Context
	TenantId   string
	UserId     uint
	PlatformId string
}

// Context 查询仪表盘身份
func (l *DashboardLogic) Context() (any, error) {
	scope, err := dashboardscope.Resolve(l.Ctx, l.TenantId, l.UserId, l.PlatformId)
	if err != nil {
		return scopeError(err)
	}
	labels := map[string]string{
		dashboardscope.Platform: "全平台",
		dashboardscope.Tenant:   "当前租户",
		dashboardscope.User:     "个人工作台",
		dashboardscope.Welcome:  "系统首页",
	}
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"dashboard_type": scope.Kind,
			"scope_label":    labels[scope.Kind],
		},
	}, nil
}

// Overview 查询仪表盘账户概览
func (l *DashboardLogic) Overview(req featurereq.DashboardOverviewRequest) (any, error) {
	period, err := dashboardscope.NewPeriod(req.Days)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	scope, err := dashboardscope.Resolve(l.Ctx, l.TenantId, l.UserId, l.PlatformId)
	if err != nil {
		return scopeError(err)
	}
	metrics := map[string]any{
		"tenant_count":       int64(0),
		"customer_count":     int64(0),
		"new_customer_count": int64(0),
		"balance":            float64(0),
		"frozen_balance":     float64(0),
		"consumed":           float64(0),
		"customer_consumed":  float64(0),
	}
	growth := make([]map[string]any, 0, period.Days)
	consumption := make([]map[string]any, 0, period.Days)
	for _, date := range period.Dates {
		growth = append(growth, map[string]any{"date": date, "tenants": int64(0), "customers": int64(0)})
		consumption = append(consumption, map[string]any{"date": date, "tenant": float64(0), "user": float64(0)})
	}
	if err := l.accountSnapshot(scope, metrics); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询仪表盘账户失败", err)
	}
	if scope.Kind != dashboardscope.User {
		if err := l.customerGrowth(scope, period, metrics, growth); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询仪表盘用户增长失败", err)
		}
		if err := l.tenantConsumption(scope, period, metrics, consumption); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询租户算力消耗失败", err)
		}
	}
	if scope.Kind != dashboardscope.Platform {
		if err := l.userConsumption(scope, period, metrics, consumption); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询用户算力消耗失败", err)
		}
	}
	var personnel fit.H
	if scope.Kind == dashboardscope.Tenant {
		personnel, err = l.tenantPersonnel(scope, period, metrics, growth)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询租户人员概况失败", err)
		}
	}
	var logins fit.H
	if scope.Kind == dashboardscope.Tenant {
		logins, err = l.tenantLogins(scope, period)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询租户登录活跃失败", err)
		}
	}
	ranking, err := l.consumptionRanking(scope, period)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询算力消耗排行失败", err)
	}
	result := fit.H{
		"scope":       scope.Kind,
		"days":        period.Days,
		"dates":       period.Dates,
		"metrics":     metrics,
		"growth":      growth,
		"consumption": consumption,
		"ranking":     ranking,
	}
	if personnel != nil {
		result["personnel"] = personnel
	}
	if logins != nil {
		result["logins"] = logins
	}
	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

func (l *DashboardLogic) accountSnapshot(scope dashboardscope.Scope, metrics map[string]any) error {
	if scope.Kind == dashboardscope.Platform {
		return nil
	}
	if scope.Kind == dashboardscope.Tenant {
		var account models.TenantAccount
		if err := fit.HandleGormQueryError(l.DB.Select("balance, freeze_amount").
			Where("tenant_id = ?", scope.TenantId).Limit(1).Find(&account).Error); err != nil {
			return err
		}
		metrics["balance"], metrics["frozen_balance"] = account.Balance, account.FreezeAmount
		return nil
	}
	var account models.UserAccount
	if err := fit.HandleGormQueryError(l.DB.Select("balance, freeze_amount").
		Where("tenant_id = ? AND user_id = ?", scope.TenantId, scope.UserId).Limit(1).Find(&account).Error); err != nil {
		return err
	}
	metrics["balance"], metrics["frozen_balance"] = account.Balance, account.FreezeAmount
	return nil
}

func (l *DashboardLogic) customerQuery(scope dashboardscope.Scope) *gorm.DB {
	query := l.DB.Model(&models.User{}).Where("platform_id LIKE ? AND status <> ?", "3%", 2)
	if scope.Kind != dashboardscope.Platform {
		query = query.Where("tenant_id = ?", scope.TenantId)
	}
	return query
}

func (l *DashboardLogic) customerGrowth(scope dashboardscope.Scope, period dashboardscope.Period, metrics map[string]any, growth []map[string]any) error {
	var customerCount, newCustomerCount int64
	if err := fit.HandleGormQueryError(l.customerQuery(scope).Count(&customerCount).Error); err != nil {
		return err
	}
	if err := fit.HandleGormQueryError(l.customerQuery(scope).
		Where("created_at >= ? AND created_at < ?", period.Start, period.End).Count(&newCustomerCount).Error); err != nil {
		return err
	}
	metrics["customer_count"], metrics["new_customer_count"] = customerCount, newCustomerCount
	var customers []map[string]any
	if err := fit.HandleGormQueryError(l.customerQuery(scope).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COUNT(*) AS value").
		Where("created_at >= ? AND created_at < ?", period.Start, period.End).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&customers).Error); err != nil {
		return err
	}
	customerDays := dailyValues(customers)
	var tenants []map[string]any
	if scope.Kind == dashboardscope.Platform {
		var tenantCount int64
		if err := fit.HandleGormQueryError(l.DB.Model(&models.Tenant{}).Where("status <> ?", 3).Count(&tenantCount).Error); err != nil {
			return err
		}
		metrics["tenant_count"] = tenantCount
		if err := fit.HandleGormQueryError(l.DB.Model(&models.Tenant{}).
			Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COUNT(*) AS value").
			Where("status <> ? AND created_at >= ? AND created_at < ?", 3, period.Start, period.End).
			Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&tenants).Error); err != nil {
			return err
		}
	}
	tenantDays := dailyValues(tenants)
	for _, row := range growth {
		date := row["date"].(string)
		row["customers"] = int64(customerDays[date])
		row["tenants"] = int64(tenantDays[date])
	}
	return nil
}

func (l *DashboardLogic) tenantRecordQuery(scope dashboardscope.Scope, period dashboardscope.Period) *gorm.DB {
	query := l.DB.Model(&models.TenantAccountRecord{}).
		Where("account_type = ? AND biz_type <> ''", biztype.TenantAccountTypeBalance).
		Where("((type IN ? AND amount < 0) OR (type = ? AND amount > 0))",
			[]biztype.TenantRecordType{biztype.TenantRecordConsume, biztype.TenantRecordDeductFrozen}, biztype.TenantRecordRefund).
		Where("created_at >= ? AND created_at < ?", period.Start, period.End)
	if scope.Kind != dashboardscope.Platform {
		query = query.Where("tenant_id = ?", scope.TenantId)
	}
	return query
}

func (l *DashboardLogic) userRecordQuery(scope dashboardscope.Scope, period dashboardscope.Period) *gorm.DB {
	query := l.DB.Model(&models.UserAccountRecord{}).
		Where("tenant_id = ? AND biz_type <> ''", scope.TenantId).
		Where("((type IN ? AND amount < 0) OR (type = ? AND amount > 0))",
			[]string{string(biztype.UserAccountRecordTypeDeductFrozen), "consume"}, biztype.UserAccountRecordTypeRefund).
		Where("created_at >= ? AND created_at < ?", period.Start, period.End)
	if scope.Kind == dashboardscope.User {
		query = query.Where("user_id = ?", scope.UserId)
	} else {
		query = query.Where("user_id IN (?)", l.customerQuery(scope).Select("id"))
	}
	return query
}

func (l *DashboardLogic) tenantConsumption(scope dashboardscope.Scope, period dashboardscope.Period, metrics map[string]any, consumption []map[string]any) error {
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.tenantRecordQuery(scope, period).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COALESCE(SUM(-amount), 0) AS value").
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&rows).Error); err != nil {
		return err
	}
	values := dailyValues(rows)
	var total float64
	for _, row := range consumption {
		value := values[row["date"].(string)]
		row["tenant"] = value
		total += value
	}
	metrics["consumed"] = math.Round(total*100) / 100
	return nil
}

func (l *DashboardLogic) userConsumption(scope dashboardscope.Scope, period dashboardscope.Period, metrics map[string]any, consumption []map[string]any) error {
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.userRecordQuery(scope, period).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COALESCE(SUM(-amount), 0) AS value").
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&rows).Error); err != nil {
		return err
	}
	values := dailyValues(rows)
	userCounts := map[string]int64{}
	if scope.Kind == dashboardscope.Tenant {
		var countRows []map[string]any
		if err := fit.HandleGormQueryError(l.userRecordQuery(scope, period).
			Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COUNT(DISTINCT user_id) AS value").
			Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&countRows).Error); err != nil {
			return err
		}
		for _, row := range countRows {
			userCounts[textValue(row["date"])] = countValue(row["value"])
		}
	}
	var total float64
	for _, row := range consumption {
		date := row["date"].(string)
		value := values[date]
		row["user"] = value
		if count, ok := userCounts[date]; ok {
			row["users"] = count
		}
		total += value
	}
	total = math.Round(total*100) / 100
	if scope.Kind == dashboardscope.User {
		metrics["consumed"] = total
	} else {
		metrics["customer_consumed"] = total
	}
	return nil
}

func (l *DashboardLogic) consumptionRanking(scope dashboardscope.Scope, period dashboardscope.Period) ([]map[string]any, error) {
	rows := make([]map[string]any, 0)
	if scope.Kind == dashboardscope.Platform {
		records := l.tenantRecordQuery(scope, period).Select("tenant_id, SUM(-amount) AS value").Group("tenant_id").Having("SUM(-amount) > 0")
		query := l.DB.Table("(?) AS r", records).
			Select("r.tenant_id AS id, COALESCE(NULLIF(t.tenant_name, ''), r.tenant_id) AS name, r.value").
			Joins(fmt.Sprintf("LEFT JOIN %s AS t ON t.tenant_id = r.tenant_id AND t.deleted_at IS NULL", dbtable.MySQL(models.Tenant{}.TableName()))).
			Order("r.value DESC, r.tenant_id ASC").Limit(10)
		if err := fit.HandleGormQueryError(query.Find(&rows).Error); err != nil {
			return nil, err
		}
		return rows, nil
	}
	if scope.Kind == dashboardscope.Tenant {
		records := l.userRecordQuery(scope, period).Select("user_id, SUM(-amount) AS value").Group("user_id").Having("SUM(-amount) > 0")
		query := l.DB.Table("(?) AS r", records).
			Select("r.user_id AS id, COALESCE(NULLIF(u.nick_name, ''), CAST(r.user_id AS CHAR)) AS name, r.value").
			Joins(fmt.Sprintf("LEFT JOIN %s AS u ON u.id = r.user_id AND u.tenant_id = ? AND u.deleted_at IS NULL", dbtable.MySQL(new(models.User).TableName())), scope.TenantId).
			Order("r.value DESC, r.user_id ASC").Limit(10)
		if err := fit.HandleGormQueryError(query.Find(&rows).Error); err != nil {
			return nil, err
		}
		return rows, nil
	}
	if err := fit.HandleGormQueryError(l.userRecordQuery(scope, period).
		Select("biz_type AS name, SUM(-amount) AS value").Group("biz_type").Having("SUM(-amount) > 0").
		Order("value DESC, biz_type ASC").Limit(10).Find(&rows).Error); err != nil {
		return nil, err
	}
	labels := map[string]string{
		"ai_diagnose":                      "品牌诊断",
		"ai_diagnose_task":                 "品牌诊断",
		"ai_diagnose_optimize_report":      "诊断优化报告",
		"ai_distillation_extension":        "内容蒸馏",
		"ai_distillation_extension_finish": "内容蒸馏结算",
		"ai_suite_task":                    "商品套图",
		"ai_fashion_task":                  "服饰套图",
		"ai_fashion_plan":                  "服饰策划",
		"ai_fashion_model":                 "模特生成",
		"ai_assist_writing":                "AI帮写",
		"site_build":                       "网站构建",
		"site_refinement_agent":            "网站优化",
		"cloud_storage_activate":           "云空间开通",
		"submission_single_media_order":    "单媒体投稿",
		"smart_publish_task":               "智能发布",
	}
	for _, row := range rows {
		key := textValue(row["name"])
		row["id"] = key
		if label := labels[key]; label != "" {
			row["name"] = label
		}
	}
	return rows, nil
}

func dailyValues(rows []map[string]any) map[string]float64 {
	values := make(map[string]float64, len(rows))
	for _, row := range rows {
		value, _ := strconv.ParseFloat(textValue(row["value"]), 64)
		values[textValue(row["date"])] = value
	}
	return values
}

func textValue(value any) string {
	if bytes, ok := value.([]byte); ok {
		return string(bytes)
	}
	return fmt.Sprint(value)
}

func scopeError(err error) (any, error) {
	if errors.Is(err, dashboardscope.ErrIdentity) {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	return fres.InternalErrResp(fres.StatusInternalErr, "查询仪表盘权限失败", err)
}
