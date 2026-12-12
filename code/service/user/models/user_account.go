package models

import (
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type UserAccount struct {
	fit.Model
	UserId            uint    `json:"user_id,omitempty" gorm:"unique"`
	User              User    `json:"-" gorm:"foreignKey:UserId"`
	TenantId          string  `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id(6位数)"`
	Income            float64 `json:"income" gorm:"type:decimal(10,2);not null;comment:总收入"`
	Outcome           float64 `json:"outcome" gorm:"type:decimal(10,2);not null;comment:总支出"`
	Balance           float64 `json:"balance" gorm:"type:decimal(10,2);not null;comment:可用算力"`
	FreezeAmount      float64 `json:"freeze_amount" gorm:"type:decimal(10,2);not null;comment:冻结/不可用金额"`
	WithdrawAmount    float64 `json:"withdraw_amount" gorm:"type:decimal(10,2);not null;comment:提现中金额"`
	MinWithdrawAmount float64 `json:"min_withdraw_amount,omitempty" gorm:"type:decimal(10,2);not null;comment:最低提现金额"`
	Version           int     `json:"version" gorm:"type:int;not null;default:0;comment:乐观锁版本号"`
}

func (UserAccount) TableName() string { return "sourcebuild-geo-user-account" }

type UserAccountRecord struct {
	fit.Model
	UserId             uint                          `json:"user_id" gorm:"type:bigint;not null;comment:用户ID"`
	User               User                          `json:"-" gorm:"foreignKey:UserId"`
	UserAccountId      uint                          `json:"user_account_id" gorm:"type:bigint;not null;comment:账户ID"`
	UserAccount        UserAccount                   `json:"-" gorm:"foreignKey:UserAccountId"`
	TenantId           string                        `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id(6位数)"`
	RecordOn           uint64                        `json:"record_on" gorm:"type:bigint;not null;comment:流水单号"`
	DistributedId      string                        `json:"distributed_id" gorm:"type:varchar(32);comment:分布式ID(分布式事务时有值)"`
	OperationId        string                        `json:"operation_id,omitempty" gorm:"type:varchar(64);index;comment:幂等操作id"`
	Subject            string                        `json:"subject" gorm:"type:varchar(128);not null;comment:交易主题"`
	BeforeBalance      float64                       `json:"before_balance" goturm:"type:decimal(10,2);not null;comment:交易前算力"`
	Amount             float64                       `json:"amount" gorm:"type:decimal(10,2);not null;comment:变动的金额(正负数)"`
	AfterBalance       float64                       `json:"after_balance" gorm:"type:decimal(10,2);not null;comment:交易后算力"`
	BeforeFreezeAmount float64                       `json:"before_freeze_amount,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:交易前冻结算力"`
	AfterFreezeAmount  float64                       `json:"after_freeze_amount,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:交易后冻结算力"`
	BizType            string                        `json:"biz_type" gorm:"type:varchar(64);comment:业务类型"`
	BizId              string                        `json:"biz_id" gorm:"type:varchar(64);comment:业务id"`
	Type               biztype.UserAccountRecordType `json:"type" gorm:"type:varchar(32);not null;comment:类型"`
	StatusText         string                        `json:"status_text" gorm:"type:varchar(20);not null;comment:状态字符串 例如:支付成功、支付取消等"`
	Remarks            string                        `json:"remarks" gorm:"type:varchar(128);comment:备注"`
}

func (UserAccountRecord) TableName() string { return "sourcebuild-geo-user-account-record" }
