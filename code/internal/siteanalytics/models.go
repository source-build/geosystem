package siteanalytics

import "time"

type Owner struct {
	TenantID      string
	CreatorUserID uint
	ProjectID     uint
}

type SiteVisitEvent struct {
	ID            uint64    `gorm:"type:bigint;primaryKey;autoIncrement;comment:记录ID"`
	TenantID      string    `gorm:"type:varchar(6);not null;comment:租户ID"`
	CreatorUserID uint      `gorm:"type:bigint;not null;comment:创建用户ID"`
	ProjectID     uint      `gorm:"type:bigint;not null;uniqueIndex:uk_site_visit_event,priority:1;index:idx_site_visit_event_project_created,priority:1;comment:站点项目ID"`
	EventID       string    `gorm:"type:varchar(64);not null;uniqueIndex:uk_site_visit_event,priority:2;comment:浏览事件标识"`
	ClientIP      *string   `gorm:"type:inet;comment:可信来源IP，未知为空"`
	VisitorHash   string    `gorm:"type:varchar(64);not null;default:'';comment:项目级匿名访客摘要，无浏览器标识或历史未知为空串"`
	Path          string    `gorm:"type:varchar(512);not null;default:'';comment:访问页面路径，历史未知为空串"`
	Host          string    `gorm:"type:varchar(128);not null;default:'';comment:访问域名，历史未知为空串"`
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;index:idx_site_visit_event_created;index:idx_site_visit_event_project_created,priority:2;comment:采集时间"`
}

func (SiteVisitEvent) TableName() string { return "sourcebuild-geo-site-visit-event" }

type SiteVisitDailyVisitor struct {
	ID            uint64 `gorm:"type:bigint;primaryKey;autoIncrement;comment:记录ID"`
	TenantID      string `gorm:"type:varchar(6);not null;comment:租户ID"`
	CreatorUserID uint   `gorm:"type:bigint;not null;comment:创建用户ID"`
	ProjectID     uint   `gorm:"type:bigint;not null;uniqueIndex:uk_site_visit_daily_visitor,priority:1;comment:站点项目ID"`
	Date          string `gorm:"type:date;not null;uniqueIndex:uk_site_visit_daily_visitor,priority:2;index:idx_site_visit_daily_visitor_date;comment:统计日期"`
	Dimension     string `gorm:"type:varchar(16);not null;uniqueIndex:uk_site_visit_daily_visitor,priority:3;comment:维度 total总计 page页面 referrer来源 source推广来源 medium推广媒介 campaign推广活动 device设备 host域名"`
	Value         string `gorm:"type:varchar(512);not null;uniqueIndex:uk_site_visit_daily_visitor,priority:4;comment:维度值"`
	VisitorHash   string `gorm:"type:varchar(64);not null;uniqueIndex:uk_site_visit_daily_visitor,priority:5;comment:项目级匿名访客摘要"`
}

func (SiteVisitDailyVisitor) TableName() string { return "sourcebuild-geo-site-visit-daily-visitor" }

type SiteVisitDaily struct {
	ID            uint64 `gorm:"type:bigint;primaryKey;autoIncrement;comment:记录ID"`
	TenantID      string `gorm:"type:varchar(6);not null;comment:租户ID"`
	CreatorUserID uint   `gorm:"type:bigint;not null;comment:创建用户ID"`
	ProjectID     uint   `gorm:"type:bigint;not null;uniqueIndex:uk_site_visit_daily,priority:1;comment:站点项目ID"`
	Date          string `gorm:"type:date;not null;uniqueIndex:uk_site_visit_daily,priority:2;index:idx_site_visit_daily_date;comment:统计日期"`
	Dimension     string `gorm:"type:varchar(16);not null;uniqueIndex:uk_site_visit_daily,priority:3;comment:维度 total总计 page页面 referrer来源 source推广来源 medium推广媒介 campaign推广活动 device设备 host域名"`
	Value         string `gorm:"type:varchar(512);not null;uniqueIndex:uk_site_visit_daily,priority:4;comment:维度值"`
	PV            int64  `gorm:"column:pv;type:bigint;not null;default:0;comment:页面浏览次数"`
}

func (SiteVisitDaily) TableName() string { return "sourcebuild-geo-site-visit-daily" }

type SiteRequestDaily struct {
	ID            uint64 `gorm:"type:bigint;primaryKey;autoIncrement;comment:记录ID"`
	TenantID      string `gorm:"type:varchar(6);not null;comment:租户ID"`
	CreatorUserID uint   `gorm:"type:bigint;not null;comment:创建用户ID"`
	ProjectID     uint   `gorm:"type:bigint;not null;uniqueIndex:uk_site_request_daily,priority:1;comment:站点项目ID"`
	Date          string `gorm:"type:date;not null;uniqueIndex:uk_site_request_daily,priority:2;index:idx_site_request_daily_date;comment:统计日期"`
	Path          string `gorm:"type:varchar(512);not null;uniqueIndex:uk_site_request_daily,priority:3;comment:规范页面路径或错误归类桶"`
	Host          string `gorm:"type:varchar(128);not null;uniqueIndex:uk_site_request_daily,priority:4;comment:访问域名"`
	Requests      int64  `gorm:"type:bigint;not null;default:0;comment:页面请求次数"`
	NotFound      int64  `gorm:"type:bigint;not null;default:0;comment:页面404次数"`
	ServerErrors  int64  `gorm:"type:bigint;not null;default:0;comment:页面5xx次数"`
	DurationMS    int64  `gorm:"column:duration_ms;type:bigint;not null;default:0;comment:累计服务端响应毫秒"`
	MaxDurationMS int64  `gorm:"column:max_duration_ms;type:bigint;not null;default:0;comment:最大服务端响应毫秒"`
}

func (SiteRequestDaily) TableName() string { return "sourcebuild-geo-site-request-daily" }
