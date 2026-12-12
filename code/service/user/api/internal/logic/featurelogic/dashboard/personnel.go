package dashboard

import (
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type personnelGroup struct {
	Total    int64
	Newly    int64
	Logged   int64
	Statuses map[int]int64
}

func (l *DashboardLogic) tenantPersonnel(scope dashboardscope.Scope, period dashboardscope.Period, metrics map[string]any, growth []map[string]any) (fit.H, error) {
	members, err := l.personnelGroup(scope, period, biztype.PlatformIDPrefixAdmin)
	if err != nil {
		return nil, err
	}
	customerStatuses, customerLogged, err := l.personnelExtra(scope, period, biztype.PlatformIDPrefixMerchant)
	if err != nil {
		return nil, err
	}
	memberDays, err := l.personnelDaily(scope, period, biztype.PlatformIDPrefixAdmin)
	if err != nil {
		return nil, err
	}
	metrics["member_count"] = members.Total
	metrics["new_member_count"] = members.Newly
	for _, row := range growth {
		date := row["date"].(string)
		row["members"] = int64(memberDays[date])
	}
	attributes, err := l.customerAttributes(scope)
	if err != nil {
		return nil, err
	}
	return fit.H{
		"customers": l.personnelPayload(
			metrics["customer_count"], metrics["new_customer_count"], customerLogged, customerStatuses, attributes),
		"members": l.personnelPayload(
			members.Total, members.Newly, members.Logged, members.Statuses, nil),
	}, nil
}

func (l *DashboardLogic) customerAttributes(scope dashboardscope.Scope) (fit.H, error) {
	var genderRows []map[string]any
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, biztype.PlatformIDPrefixMerchant).
		Select("gender AS gender_key, COUNT(*) AS value").Group("gender").Find(&genderRows).Error); err != nil {
		return nil, err
	}
	genders := map[int]int64{}
	for _, row := range genderRows {
		genders[int(int8(countValue(row["gender_key"])))] = countValue(row["value"])
	}
	var identified int64
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, biztype.PlatformIDPrefixMerchant).
		Where("identification = 1").Count(&identified).Error); err != nil {
		return nil, err
	}
	regions := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, biztype.PlatformIDPrefixMerchant).
		Select("province AS name, COUNT(*) AS value").
		Where("province <> ''").Group("province").Order("value DESC, name ASC").Limit(5).Find(&regions).Error); err != nil {
		return nil, err
	}
	return fit.H{
		"male":       genders[2],
		"female":     genders[1],
		"unknown":    genders[0],
		"identified": identified,
		"regions":    regions,
	}, nil
}

func (l *DashboardLogic) personnelPayload(total, newly, logged any, statuses map[int]int64, attributes fit.H) fit.H {
	payload := fit.H{
		"total":    total,
		"new":      newly,
		"logged":   logged,
		"enabled":  statuses[0],
		"disabled": statuses[1],
		"locked":   statuses[3],
		"unbound":  statuses[4],
	}
	if attributes != nil {
		payload["attributes"] = attributes
	}
	return payload
}

func (l *DashboardLogic) personnelGroup(scope dashboardscope.Scope, period dashboardscope.Period, prefix biztype.PlatformIDPrefix) (personnelGroup, error) {
	group := personnelGroup{Statuses: map[int]int64{}}
	var statusRows []map[string]any
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, prefix).
		Select("status AS status_key, COUNT(*) AS status_total").
		Group("status").Find(&statusRows).Error); err != nil {
		return group, err
	}
	for _, row := range statusRows {
		group.Statuses[int(int8(countValue(row["status_key"])))] = countValue(row["status_total"])
		group.Total += countValue(row["status_total"])
	}
	newly, logged, err := l.personnelCounts(scope, period, prefix)
	if err != nil {
		return group, err
	}
	group.Newly, group.Logged = newly, logged
	return group, nil
}

func (l *DashboardLogic) personnelExtra(scope dashboardscope.Scope, period dashboardscope.Period, prefix biztype.PlatformIDPrefix) (map[int]int64, int64, error) {
	statuses := map[int]int64{}
	var statusRows []map[string]any
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, prefix).
		Select("status AS status_key, COUNT(*) AS status_total").
		Group("status").Find(&statusRows).Error); err != nil {
		return statuses, 0, err
	}
	for _, row := range statusRows {
		statuses[int(int8(countValue(row["status_key"])))] = countValue(row["status_total"])
	}
	_, logged, err := l.personnelCounts(scope, period, prefix)
	return statuses, logged, err
}

func (l *DashboardLogic) personnelCounts(scope dashboardscope.Scope, period dashboardscope.Period, prefix biztype.PlatformIDPrefix) (int64, int64, error) {
	var newly int64
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, prefix).
		Where("created_at >= ? AND created_at < ?", period.Start, period.End).
		Count(&newly).Error); err != nil {
		return 0, 0, err
	}
	var logged int64
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, prefix).
		Where("last_login >= ? AND last_login < ?", period.Start, period.End).
		Count(&logged).Error); err != nil {
		return 0, 0, err
	}
	return newly, logged, nil
}

func (l *DashboardLogic) personnelDaily(scope dashboardscope.Scope, period dashboardscope.Period, prefix biztype.PlatformIDPrefix) (map[string]float64, error) {
	var rows []map[string]any
	if err := fit.HandleGormQueryError(l.personnelQuery(scope, prefix).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS date, COUNT(*) AS value").
		Where("created_at >= ? AND created_at < ?", period.Start, period.End).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Find(&rows).Error); err != nil {
		return nil, err
	}
	return dailyValues(rows), nil
}

func (l *DashboardLogic) personnelQuery(scope dashboardscope.Scope, prefix biztype.PlatformIDPrefix) *gorm.DB {
	return l.DB.Model(&models.User{}).
		Where("tenant_id = ? AND platform_id LIKE ? AND status <> ?", scope.TenantId, prefix+"%", 2)
}

func (l *DashboardLogic) tenantLogins(scope dashboardscope.Scope, period dashboardscope.Period) (fit.H, error) {
	query := l.DB.Table(dbtable.MySQL(models.LoginRecord{}.TableName())+" AS lr").
		Joins("INNER JOIN "+dbtable.MySQL(new(models.User).TableName())+" AS u ON u.id = lr.user_id AND u.tenant_id = ? AND u.deleted_at IS NULL", scope.TenantId).
		Where("lr.created_at >= ? AND lr.created_at < ?", period.Start, period.End)
	var totals []map[string]any
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("COUNT(*) AS login_count, COUNT(DISTINCT lr.user_id) AS user_count").Find(&totals).Error); err != nil {
		return nil, err
	}
	var days []map[string]any
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("DATE_FORMAT(lr.created_at, '%Y-%m-%d') AS date, COUNT(*) AS value, COUNT(DISTINCT lr.user_id) AS users").
		Group("DATE_FORMAT(lr.created_at, '%Y-%m-%d')").Find(&days).Error); err != nil {
		return nil, err
	}
	places := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("lr.place AS name, COUNT(*) AS value").
		Where("lr.place <> ''").Group("lr.place").Order("value DESC, name ASC").Limit(5).Find(&places).Error); err != nil {
		return nil, err
	}
	methods := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("lr.login_method AS name, COUNT(*) AS value").
		Where("lr.login_method <> ''").Group("lr.login_method").Order("value DESC").Limit(6).Find(&methods).Error); err != nil {
		return nil, err
	}
	deviceTypes := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("lr.device_type AS name, COUNT(*) AS value").
		Group("lr.device_type").Order("value DESC").Limit(6).Find(&deviceTypes).Error); err != nil {
		return nil, err
	}
	recent := make([]map[string]any, 0)
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select("u.nick_name AS name, u.platform_id AS platform, lr.login_method AS method, lr.place AS place, lr.device_type AS device, lr.created_at AS created_at").
		Order("lr.created_at DESC").Limit(6).Find(&recent).Error); err != nil {
		return nil, err
	}
	dayRows := map[string]map[string]int64{}
	for _, row := range days {
		dayRows[textValue(row["date"])] = map[string]int64{
			"value": countValue(row["value"]),
			"users": countValue(row["users"]),
		}
	}
	trend := make([]map[string]any, 0, len(period.Dates))
	for _, date := range period.Dates {
		row := dayRows[date]
		trend = append(trend, map[string]any{"date": date, "count": row["value"], "users": row["users"]})
	}
	total, users := int64(0), int64(0)
	if len(totals) > 0 {
		total = countValue(totals[0]["login_count"])
		users = countValue(totals[0]["user_count"])
	}
	return fit.H{"total": total, "users": users, "trend": trend, "places": places,
		"methods": methods, "deviceTypes": deviceTypes, "recent": recent}, nil
}

func countValue(value any) int64 {
	count, _ := strconv.ParseInt(textValue(value), 10, 64)
	return count
}
