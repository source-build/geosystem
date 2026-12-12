package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type CustomerReceivedNotificationInbox struct {
	fit.Model
	ReceivedNotificationID uint       `json:"received_notification_id" gorm:"type:bigint;not null;uniqueIndex:idx_customer_notification_inbox_recipient;comment:原接收通知编号"`
	RecipientType          string     `json:"recipient_type" gorm:"type:varchar(16);not null;uniqueIndex:idx_customer_notification_inbox_recipient;index:idx_customer_notification_inbox_list;index:idx_customer_notification_inbox_unread;comment:接收方类型 tenant租户 admin超级管理员"`
	RecipientID            string     `json:"recipient_id" gorm:"type:varchar(32);not null;uniqueIndex:idx_customer_notification_inbox_recipient;index:idx_customer_notification_inbox_list;index:idx_customer_notification_inbox_unread;comment:接收方编号 租户编号或管理员用户编号"`
	RecipientName          string     `json:"recipient_name" gorm:"type:varchar(64);not null;comment:接收方名称快照"`
	DeliveryID             string     `json:"delivery_id" gorm:"type:varchar(64);not null;comment:投递编号"`
	NotificationType       string     `json:"notification_type" gorm:"type:varchar(16);not null;comment:通知类型 version版本更新 announcement公告 todo待办提醒"`
	VersionCode            *int64     `json:"version_code" gorm:"type:bigint;comment:版本数字序号"`
	Version                *string    `json:"version" gorm:"type:varchar(128);comment:展示版本"`
	Title                  string     `json:"title" gorm:"type:varchar(256);not null;comment:通知标题"`
	Content                string     `json:"content" gorm:"type:text;not null;comment:通知内容"`
	BannerEnabled          bool       `json:"banner_enabled" gorm:"type:boolean;not null;default:false;comment:是否开启顶部通知条"`
	BannerColor            string     `json:"banner_color" gorm:"type:varchar(32);not null;default:'';comment:顶部通知条颜色 primary蓝 success绿 warning橙 danger红 info灰或#RRGGBB"`
	BannerExpireAt         *time.Time `json:"banner_expire_at" gorm:"type:timestamptz;comment:顶部通知条展示截止时间 空为不限制"`
	PublishedAt            time.Time  `json:"published_at" gorm:"type:timestamptz;not null;comment:通知发布时间"`
	ReadAt                 *time.Time `json:"read_at" gorm:"type:timestamptz;index:idx_customer_notification_inbox_unread;comment:接收方首次查看时间"`
}

func (CustomerReceivedNotificationInbox) TableName() string {
	return "sourcebuild-geo-customer-received-notification-inbox"
}
