package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type Device struct {
	fit.Model
	TenantId      string     `json:"tenant_id" gorm:"type:varchar(6);comment:租户id,设备类型为用户设备时必填"`
	UserId        uint       `json:"user_id"  gorm:"type:bigint;comment:用户id,设备类型为用户设备时必填"`
	Name          string     `json:"name,omitempty" gorm:"type:varchar(32);comment:名称"`
	Code          string     `json:"code,omitempty" gorm:"type:varchar(24);not null;comment:设备码，22位uuid"`
	MachineCode   string     `json:"machine_code,omitempty" gorm:"type:varchar(128);not null;comment:机器码，用于唯一标识设备"`
	DeviceEnv     string     `json:"device_env,omitempty" gorm:"type:varchar(50);not null;comment:设备环境 macos/linux/windows"`
	DeviceType    uint8      `json:"device_type,omitempty" gorm:"type:tinyint;not null;default:1;comment:设备类型 1:系统设备 2:用户设备"`
	BindAt        *time.Time `json:"bind_at,omitempty" gorm:"type:datetime;comment:绑定时间"`
	LastActiveAt  *time.Time `json:"last_active_at" gorm:"type:datetime(6);comment:最后活跃时间"`
	BindIP        string     `json:"bind_ip,omitempty" gorm:"type:varchar(15);comment:绑定时使用的ip"`
	IsAiDiagnosis uint8      `json:"is_ai_diagnosis,omitempty" gorm:"type:tinyint;comment:是否能使用ai诊断功能 0:否 1:是"`
	Status        uint8      `json:"status,omitempty" gorm:"type:tinyint;default:0;comment:状态 0:未绑定 1:已绑定 2:禁用中"`
}

func (Device) TableName() string {
	return "sourcebuild-geo-device"
}
