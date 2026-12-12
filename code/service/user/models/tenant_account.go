package models

import (
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type TenantAccount struct {
	fit.Model
	UserId   uint   `json:"user_id,omitempty" gorm:"unique"`
	User     User   `json:"-" gorm:"foreignKey:UserId"`
	TenantId string `json:"tenant_id,omitempty" gorm:"type:varchar(6);unique;not null;comment:租户id(6位数)"`

	Balance      float64 `json:"balance" gorm:"type:decimal(10,2);not null;default:0;comment:可用算力"`
	FreezeAmount float64 `json:"freeze_amount" gorm:"type:decimal(10,2);not null;default:0;comment:冻结算力(不可用,卡密/提现等占用)"`

	TotalRecharge float64 `json:"total_recharge" gorm:"type:decimal(10,2);not null;default:0;comment:累计充值(算力)"`
	TotalConsume  float64 `json:"total_consume" gorm:"type:decimal(10,2);not null;default:0;comment:累计消费(算力)"`
	TotalWithdraw float64 `json:"total_withdraw" gorm:"type:decimal(10,2);not null;default:0;comment:累计提现"`

	Version int `json:"version" gorm:"type:int;not null;default:0;comment:乐观锁版本号"`

	WithdrawAmount float64 `json:"withdraw_amount" gorm:"type:decimal(10,2);not null;default:0;comment:提现中金额"`
}

func (TenantAccount) TableName() string { return "sourcebuild-geo-tenant-account" }

func (t TenantAccount) IsMasterTenant() bool {
	return t.TenantId == "000000"
}

type TenantAccountRecord struct {
	fit.Model
	TenantId           string                   `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户id(6位数)"`
	TenantAccount      uint                     `json:"tenant_account_id" gorm:"type:bigint;not null;comment:账户ID"`
	RecordOn           uint64                   `json:"record_on" gorm:"type:bigint;not null;comment:流水单号"`
	OperationId        string                   `json:"operation_id,omitempty" gorm:"type:varchar(64);index;comment:幂等操作id"`
	OperatorId         uint                     `json:"operator_id" gorm:"type:bigint;not null;comment:操作人用户ID"`
	OperatorRole       string                   `json:"operator_role" gorm:"type:varchar(32);comment:操作人角色(master_tenant/tenant/admin)"`
	AccountType        string                   `json:"account_type" gorm:"type:varchar(20);not null;comment:账户类型:balance"`
	Type               biztype.TenantRecordType `json:"type" gorm:"type:varchar(32);not null;comment:流水类型(recharge/consume/withdraw等)"`
	Subject            string                   `json:"subject" gorm:"type:varchar(128);not null;comment:交易主题"`
	BeforeBalance      float64                  `json:"before_balance" gorm:"type:decimal(10,2);not null;comment:交易前算力"`
	Amount             float64                  `json:"amount" gorm:"type:decimal(10,2);not null;comment:变动金额(正=入 负=出)"`
	AfterBalance       float64                  `json:"after_balance" gorm:"type:decimal(10,2);not null;comment:交易后算力"`
	BeforeFreezeAmount float64                  `json:"before_freeze_amount,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:交易前冻结算力"`
	AfterFreezeAmount  float64                  `json:"after_freeze_amount,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:交易后冻结算力"`
	BizType            string                   `json:"biz_type" gorm:"type:varchar(32);comment:业务类型(关联其他微服务业务)"`
	BizId              string                   `json:"biz_id" gorm:"type:varchar(64);comment:业务ID"`
	TargetTenantId     string                   `json:"target_tenant_id" gorm:"type:varchar(6);comment:对方租户ID"`
	StatusText         string                   `json:"status_text" gorm:"type:varchar(20);not null;comment:状态文本(成功/失败/处理中)"`
	Remarks            string                   `json:"remarks" gorm:"type:varchar(255);comment:备注"`
}

func (TenantAccountRecord) TableName() string { return "sourcebuild-geo-tenant-account-record" }
