package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type CustomerReceivedNotification struct {
	fit.Model
	CustomerID       string     `json:"customer_id" gorm:"type:varchar(64);not null;uniqueIndex:idx_customer_received_delivery;comment:客户编号"`
	DeliveryID       string     `json:"delivery_id" gorm:"type:varchar(64);not null;uniqueIndex:idx_customer_received_delivery;comment:投递编号"`
	PayloadHash      string     `json:"-" gorm:"type:char(64);not null;comment:原始通知内容摘要"`
	ReadToken        string     `json:"-" gorm:"type:varchar(128);not null;comment:主站查看回报凭据"`
	NotificationType string     `json:"notification_type" gorm:"type:varchar(16);not null;comment:通知类型 version版本更新 announcement公告 todo待办提醒"`
	VersionCode      *int64     `json:"version_code" gorm:"type:bigint;comment:版本数字序号"`
	Version          *string    `json:"version" gorm:"type:varchar(128);comment:展示版本"`
	Title            string     `json:"title" gorm:"type:varchar(256);not null;comment:通知标题"`
	Content          string     `json:"content" gorm:"type:text;not null;comment:通知内容"`
	BannerEnabled    bool       `json:"banner_enabled" gorm:"type:boolean;not null;default:false;comment:是否开启顶部通知条"`
	BannerColor      string     `json:"banner_color" gorm:"type:varchar(32);not null;default:'';comment:顶部通知条颜色 primary蓝 success绿 warning橙 danger红 info灰或#RRGGBB 空为primary"`
	BannerExpireAt   *time.Time `json:"banner_expire_at" gorm:"type:timestamptz;comment:顶部通知条展示截止时间 超过后不再展示 空为不限制"`
	PublishedAt      time.Time  `json:"published_at" gorm:"type:timestamptz;not null;comment:通知发布时间"`
	ReadAt           *time.Time `json:"read_at" gorm:"type:timestamptz;index;comment:客户首次查看时间"`
	ReportStatus     string     `json:"report_status" gorm:"type:varchar(16);not null;default:idle;index:idx_customer_received_report;comment:回报状态 idle未查看 pending待回报 sending回报中 success已回报"`
	ReportAttempts   int        `json:"-" gorm:"type:integer;not null;default:0;comment:回报尝试次数"`
	NextReportAt     *time.Time `json:"-" gorm:"type:timestamptz;index:idx_customer_received_report;comment:下次回报时间或租约过期时间"`
	ReportError      string     `json:"-" gorm:"type:varchar(512);comment:最近一次回报错误"`
}

func (CustomerReceivedNotification) TableName() string {
	return "sourcebuild-geo-customer-received-notification"
}
