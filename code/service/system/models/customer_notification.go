package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type CustomerNotification struct {
	fit.Model
	NotificationType string     `json:"notification_type" gorm:"type:varchar(16);not null;index;comment:通知类型 version版本更新 announcement公告 todo待办提醒"`
	VersionCode      *int64     `json:"version_code,omitempty" gorm:"type:bigint;uniqueIndex;comment:版本更新的数字序号"`
	Version          *string    `json:"version,omitempty" gorm:"type:varchar(128);uniqueIndex;comment:版本更新的展示版本"`
	Title            string     `json:"title" gorm:"type:varchar(256);not null;comment:通知标题"`
	Content          string     `json:"content" gorm:"type:text;not null;comment:通知内容"`
	BannerEnabled    bool       `json:"banner_enabled" gorm:"type:boolean;not null;default:false;comment:是否开启顶部通知条"`
	BannerColor      string     `json:"banner_color" gorm:"type:varchar(32);not null;default:'';comment:顶部通知条颜色 primary蓝 success绿 warning橙 danger红 info灰或#RRGGBB 空为primary"`
	BannerExpireAt   *time.Time `json:"banner_expire_at" gorm:"type:timestamptz;comment:顶部通知条展示截止时间 超过后不再展示 空为不限制"`
	Status           string     `json:"status" gorm:"type:varchar(16);not null;default:draft;comment:通知状态 draft草稿 published已发布"`
	CreatedBy        uint       `json:"created_by" gorm:"type:bigint;not null;comment:创建人用户ID"`
	PublishedAt      *time.Time `json:"published_at" gorm:"type:timestamptz;comment:发布时间"`
}

func (CustomerNotification) TableName() string { return "sourcebuild-geo-customer-notification" }

type CustomerNotificationDelivery struct {
	fit.Model
	NotificationID      uint       `json:"notification_id" gorm:"type:bigint;not null;uniqueIndex:idx_customer_notification_delivery_target;comment:通知ID"`
	CustomerID          string     `json:"customer_id" gorm:"type:varchar(64);not null;uniqueIndex:idx_customer_notification_delivery_target;comment:目标客户编号"`
	DeliveryID          string     `json:"delivery_id" gorm:"type:varchar(64);not null;uniqueIndex;comment:跨重试保持不变的投递编号"`
	TargetURL           string     `json:"target_url" gorm:"type:varchar(512);not null;comment:发布时的客户通知接口地址快照"`
	KeyID               string     `json:"key_id" gorm:"type:varchar(64);not null;comment:发布时的签名密钥标识"`
	EncryptedPrivateKey string     `json:"-" gorm:"type:text;not null;comment:发布时加密私钥快照"`
	NotificationType    string     `json:"notification_type" gorm:"type:varchar(16);not null;comment:通知类型 version版本更新 announcement公告 todo待办提醒"`
	VersionCode         *int64     `json:"version_code,omitempty" gorm:"type:bigint;comment:版本更新的数字序号快照"`
	Version             *string    `json:"version,omitempty" gorm:"type:varchar(128);comment:版本更新的展示版本快照"`
	Title               string     `json:"title" gorm:"type:varchar(256);not null;comment:发布时的通知标题快照"`
	Content             string     `json:"content" gorm:"type:text;not null;comment:发布时的通知内容快照"`
	BannerEnabled       bool       `json:"banner_enabled" gorm:"type:boolean;not null;default:false;comment:发布时的是否开启顶部通知条快照"`
	BannerColor         string     `json:"banner_color" gorm:"type:varchar(32);not null;default:'';comment:发布时的顶部通知条颜色快照"`
	BannerExpireAt      *time.Time `json:"banner_expire_at" gorm:"type:timestamptz;comment:发布时的顶部通知条展示截止时间快照"`
	PublishedAt         time.Time  `json:"published_at" gorm:"type:timestamptz;not null;comment:通知发布时间快照"`
	Status              string     `json:"status" gorm:"type:varchar(16);not null;default:pending;comment:投递状态 pending待发送 sending发送中 success已确认 failed失败"`
	Attempts            int        `json:"attempts" gorm:"type:integer;not null;default:0;comment:投递尝试次数"`
	HTTPStatus          int        `json:"http_status" gorm:"type:integer;not null;default:0;comment:最近一次HTTP响应状态码"`
	LastError           string     `json:"last_error" gorm:"type:varchar(512);comment:最近一次投递错误"`
	LastAttemptAt       *time.Time `json:"last_attempt_at" gorm:"type:timestamptz;comment:最近一次尝试时间"`
	AcknowledgedAt      *time.Time `json:"acknowledged_at" gorm:"type:timestamptz;comment:客户确认接收时间"`
}

func (CustomerNotificationDelivery) TableName() string {
	return "sourcebuild-geo-customer-notification-delivery"
}

type CustomerNotificationRead struct {
	fit.Model
	DeliveryRecordID uint      `json:"delivery_record_id" gorm:"type:bigint;not null;uniqueIndex;comment:关联的通知投递记录ID"`
	NotificationID   uint      `json:"notification_id" gorm:"type:bigint;not null;uniqueIndex:idx_customer_notification_read_target;comment:通知ID"`
	CustomerID       string    `json:"customer_id" gorm:"type:varchar(64);not null;uniqueIndex:idx_customer_notification_read_target;comment:查看通知的客户编号"`
	ReadAt           time.Time `json:"read_at" gorm:"type:timestamptz;not null;comment:客户首次查看通知时间"`
}

func (CustomerNotificationRead) TableName() string {
	return "sourcebuild-geo-customer-notification-read"
}
