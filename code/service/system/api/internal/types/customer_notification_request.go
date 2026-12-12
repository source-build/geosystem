package types

import (
	"time"

	"sourcebuild.cn/code/microservices/internal/types"
)

type CreateCustomerNotificationRequest struct {
	NotificationType string     `form:"notification_type" json:"notification_type" validate:"required,oneof=version announcement todo"`
	VersionCode      *int64     `form:"version_code" json:"version_code" validate:"omitempty,gt=0,lte=9007199254740991"`
	Version          *string    `form:"version" json:"version" validate:"omitempty,max=128"`
	Title            string     `form:"title" json:"title" validate:"required,max=256"`
	Content          string     `form:"content" json:"content" validate:"required,max=20000"`
	BannerEnabled    bool       `form:"banner_enabled" json:"banner_enabled"`
	BannerColor      string     `form:"banner_color" json:"banner_color" validate:"omitempty,max=32"`
	BannerExpireAt   *time.Time `form:"banner_expire_at" json:"banner_expire_at"`
}

type EditCustomerNotificationRequest struct {
	Title          string     `form:"title" json:"title" validate:"required,max=256"`
	Content        string     `form:"content" json:"content" validate:"required,max=20000"`
	BannerEnabled  bool       `form:"banner_enabled" json:"banner_enabled"`
	BannerColor    string     `form:"banner_color" json:"banner_color" validate:"omitempty,max=32"`
	BannerExpireAt *time.Time `form:"banner_expire_at" json:"banner_expire_at"`
}

type CustomerNotificationListRequest struct {
	types.PageRequest
	Status           string `form:"status" validate:"omitempty,oneof=draft published"`
	NotificationType string `form:"notification_type" validate:"omitempty,oneof=version announcement todo"`
}

type PublishCustomerNotificationRequest struct {
	CustomerIDs []string `form:"customer_ids" json:"customer_ids" validate:"required,min=1,max=100,dive,required,max=64"`
}

type AssistCustomerNotificationWritingRequest struct {
	Purpose          string `form:"purpose" json:"purpose" validate:"required,min=5,max=2000"`
	NotificationType string `form:"notification_type" json:"notification_type" validate:"required,oneof=version announcement todo"`
	Tone             string `form:"tone" json:"tone" validate:"omitempty,oneof=professional friendly urgent concise"`
	Words            *int   `form:"words" json:"words" validate:"omitempty,gte=100,lte=10000"`
}

type CustomerNotificationDeliveryListRequest struct {
	types.PageRequest
	Status     string `form:"status" validate:"omitempty,oneof=pending sending success failed"`
	ReadStatus string `form:"read_status" validate:"omitempty,oneof=read unread"`
}
