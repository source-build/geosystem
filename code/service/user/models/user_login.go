package models

import (
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type LoginRecord struct {
	fit.Model
	UserID      uint                     `json:"user_id" json:"user_id"`
	User        User                     `json:"-" gorm:"foreignKey:UserID"`
	Place       string                   `json:"place" gorm:"type:varchar(128);not null;comment:登录地点 省市区"`
	Ip          string                   `json:"ip" gorm:"type:varchar(15);not null;comment:登录ip"`
	DeviceId    uint                     `json:"device_id" gorm:"type:bigint;not null;comment:登录设备ID(设备管理表ID)"`
	LoginMethod biztype.UserLoginMethod  `json:"login_method" gorm:"type:varchar(16);comment:登录方式"`
	DeviceType  biztype.UserLoginEnvType `json:"device_type" gorm:"type:varchar(32);not null;comment:登录环境"`
}

func (LoginRecord) TableName() string {
	return "sourcebuild-geo-login-record"
}

type LoginDeviceManage struct {
	fit.Model
	UserID     uint   `json:"user_id"`
	User       User   `json:"-" gorm:"foreignKey:UserID"`
	DeviceId   string `json:"device_id" gorm:"type:varchar(255);not null;comment:设备id(唯一码)"`
	DeviceName string `json:"device_name" gorm:"type:varchar(100);not null;comment:设备名称(如果是网页,需提供浏览器信息)"`
	LoginCount int    `json:"login_count" gorm:"type:int;not null;comment:登录次数"`
}

func (LoginDeviceManage) TableName() string {
	return "sourcebuild-geo-login-device-manage"
}
