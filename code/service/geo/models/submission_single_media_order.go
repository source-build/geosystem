package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
)

type SubmissionSingleMediaOrder struct {
	fit.Model
	OrderNo               uint64                                     `json:"order_no,omitempty" gorm:"type:bigint;not null;uniqueIndex;comment:订单号"`
	TenantID              string                                     `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户id"`
	UserID                uint                                       `json:"user_id,omitempty" gorm:"type:bigint;not null;index;comment:用户id"`
	ClaimUserID           uint                                       `json:"claim_user_id,omitempty" gorm:"type:bigint;comment:认领用户id"`
	ClaimAt               *time.Time                                 `json:"claim_at,omitempty" gorm:"type:timestamptz;comment:认领时间"`
	MediaID               uint                                       `json:"media_id,omitempty" gorm:"type:bigint;not null;index;comment:投稿媒体id"`
	Power                 float64                                    `json:"power,omitempty" gorm:"type:decimal(10,2);default:0;comment:订单总算力"`
	ArticleCount          uint                                       `json:"article_count,omitempty" gorm:"type:bigint;default:0;comment:订单文章数量"`
	PublishedArticleCount uint                                       `json:"published_article_count,omitempty" gorm:"type:bigint;default:0;comment:已发布文章数量"`
	Remark                string                                     `json:"remark,omitempty" gorm:"type:varchar(500);comment:备注"`
	CompleteAt            *time.Time                                 `json:"complete_at,omitempty" gorm:"type:timestamptz;comment:完成时间"`
	Status                bizstatus.SubmissionSingleMediaOrderStatus `json:"status,omitempty" gorm:"type:smallint;default:1;index;comment:订单状态 1待认领 2处理中 3已完成 4已退单(全部明细已退单)"`
}

func (SubmissionSingleMediaOrder) TableName() string {
	return "sourcebuild-geo-submission-single-media-order"
}

type SubmissionSingleMediaOrderItem struct {
	fit.Model
	OrderID        uint                                           `json:"order_id,omitempty" gorm:"type:bigint;not null;index;comment:订单id"`
	OrderNo        uint64                                         `json:"order_no,omitempty" gorm:"type:bigint;not null;index;comment:订单号"`
	TenantID       string                                         `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户id"`
	UserID         uint                                           `json:"user_id,omitempty" gorm:"type:bigint;not null;index;comment:用户id"`
	ArticleID      uint                                           `json:"article_id,omitempty" gorm:"type:bigint;not null;index;comment:文章id"`
	PublishURL     string                                         `json:"publish_url,omitempty" gorm:"type:varchar(500);comment:发稿地址"`
	PublishAccount string                                         `json:"publish_account,omitempty" gorm:"type:json;comment:发布账号密码"`
	AuditMsg       string                                         `json:"audit_msg,omitempty" gorm:"type:varchar(1000);comment:审核消息"`
	RefundRemark   string                                         `json:"refund_remark,omitempty" gorm:"type:varchar(500);comment:退单备注"`
	PublishUserID  uint                                           `json:"publish_user_id,omitempty" gorm:"type:bigint;comment:发稿用户id"`
	PublishTime    *time.Time                                     `json:"publish_time,omitempty" gorm:"type:timestamptz;comment:发布时间"`
	Power          float64                                        `json:"power,omitempty" gorm:"type:decimal(10,2);default:0;comment:单个明细算力"`
	Status         bizstatus.SubmissionSingleMediaOrderItemStatus `json:"status,omitempty" gorm:"type:smallint;default:1;index;comment:明细状态 1待发布 2已发布 3已退单"`
}

func (SubmissionSingleMediaOrderItem) TableName() string {
	return "sourcebuild-geo-submission-single-media-order-item"
}
