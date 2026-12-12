package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
)

type SmartPublishTask struct {
	fit.Model
	TenantID       string                           `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户id"`
	UserID         uint                             `json:"user_id,omitempty" gorm:"type:bigint;not null;index;uniqueIndex:idx_spt_idem,priority:1;comment:创建用户id"`
	Name           string                           `json:"name,omitempty" gorm:"type:varchar(100);not null;comment:任务名称"`
	IdempotencyKey string                           `json:"idempotency_key,omitempty" gorm:"type:varchar(64);not null;uniqueIndex:idx_spt_idem,priority:2;comment:幂等键(客户端生成,同用户内唯一)"`
	GroupID        uint                             `json:"group_id,omitempty" gorm:"type:bigint;not null;index;comment:媒体收藏分组id(媒体池)"`
	ArticleClassID uint                             `json:"article_class_id,omitempty" gorm:"type:bigint;not null;index;comment:文章分类id(文章池)"`
	StartTime      *time.Time                       `json:"start_time,omitempty" gorm:"type:timestamptz;not null;comment:开始时间"`
	EndTime        *time.Time                       `json:"end_time,omitempty" gorm:"type:timestamptz;not null;comment:结束时间"`
	DailyCount     int                              `json:"daily_count,omitempty" gorm:"type:integer;not null;default:1;comment:每日发布篇数"`
	Dedup          bool                             `json:"dedup,omitempty" gorm:"type:boolean;not null;default:false;comment:文章去重 开则每篇只发一次,全发完自动完成"`
	TotalBudget    float64                          `json:"total_budget,omitempty" gorm:"type:decimal(12,2);not null;default:0;comment:总预算算力(创建时冻结)"`
	SpentPower     float64                          `json:"spent_power,omitempty" gorm:"type:decimal(12,2);default:0;comment:已划扣算力"`
	PublishedCount uint                             `json:"published_count,omitempty" gorm:"type:bigint;default:0;comment:已发布篇数"`
	Status         bizstatus.SmartPublishTaskStatus `json:"status,omitempty" gorm:"type:smallint;not null;default:1;index;comment:任务状态 1进行中(可认领) 2处理中(已认领) 3已完成 4已终止"`
	ClaimUserID    uint                             `json:"claim_user_id,omitempty" gorm:"type:bigint;comment:认领运营人员id"`
	ClaimAt        *time.Time                       `json:"claim_at,omitempty" gorm:"type:timestamptz;comment:认领时间"`
	CompleteAt     *time.Time                       `json:"complete_at,omitempty" gorm:"type:timestamptz;comment:完成时间"`
	CancelAt       *time.Time                       `json:"cancel_at,omitempty" gorm:"type:timestamptz;comment:终止时间"`
	CancelReason   string                           `json:"cancel_reason,omitempty" gorm:"type:varchar(500);comment:终止原因"`
	Remark         string                           `json:"remark,omitempty" gorm:"type:varchar(500);comment:备注"`
}

func (SmartPublishTask) TableName() string {
	return "sourcebuild-geo-smart-publish-task"
}

type SmartPublishTaskItem struct {
	fit.Model
	TenantID       string                               `json:"tenant_id,omitempty" gorm:"type:varchar(6);not null;index;comment:租户id"`
	TaskID         uint                                 `json:"task_id,omitempty" gorm:"type:bigint;not null;index;comment:任务id"`
	ArticleID      uint                                 `json:"article_id,omitempty" gorm:"type:bigint;not null;comment:文章id"`
	MediaID        uint                                 `json:"media_id,omitempty" gorm:"type:bigint;not null;comment:租户媒体id"`
	Dedup          bool                                 `json:"dedup,omitempty" gorm:"type:boolean;not null;default:false;comment:是否去重(冗余自任务,用于部分唯一索引)"`
	Power          float64                              `json:"power,omitempty" gorm:"type:decimal(10,2);default:0;comment:本篇划扣算力(快照)"`
	PublishURL     string                               `json:"publish_url,omitempty" gorm:"type:varchar(500);comment:发稿地址"`
	PublishAccount string                               `json:"publish_account,omitempty" gorm:"type:json;comment:发稿账号密码"`
	PublishUserID  uint                                 `json:"publish_user_id,omitempty" gorm:"type:bigint;comment:发稿运营人员id"`
	PublishTime    *time.Time                           `json:"publish_time,omitempty" gorm:"type:timestamptz;comment:发布时间"`
	Status         bizstatus.SmartPublishTaskItemStatus `json:"status,omitempty" gorm:"type:smallint;default:1;comment:明细状态 1已发布"`
}

func (SmartPublishTaskItem) TableName() string {
	return "sourcebuild-geo-smart-publish-task-item"
}
