package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type RedemptionCode struct {
	fit.Model
	TenantId        string     `json:"tenant_id,omitempty" gorm:"type:varchar(6);index:idx_tenant_status,priority:1;comment:租户id"`
	CreatorUserId   uint       `json:"creator_user_id,omitempty" gorm:"type:bigint;not null;comment:生成者用户id(如：租户管理员)"`
	Code            string     `json:"code,omitempty" gorm:"type:varchar(32);uniqueIndex;not null;comment:卡密(兑换码)"`
	Amount          float64    `json:"amount,omitempty" gorm:"type:decimal(10,2);not null;comment:面额(算力)"`
	ExchangedUserId uint       `json:"exchanged_user_id,omitempty" gorm:"type:bigint;comment:兑换者用户id(兑换后填)"`
	ExchangedAt     *time.Time `json:"exchanged_at,omitempty" gorm:"type:datetime;comment:兑换时间"`
	Remark          string     `json:"remark,omitempty" gorm:"type:varchar(255);comment:备注"`
	Status          int8       `json:"status,omitempty" gorm:"type:tinyint;not null;default:0;index:idx_tenant_status,priority:2;comment:状态 0:未使用 1:已使用 2:已作废"`
}

func (RedemptionCode) TableName() string {
	return "sourcebuild-geo-redemption-code"
}
