package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type AccountDisable struct {
	fit.Model
	UserID      uint      `json:"user_id"`
	User        User      `json:"-" gorm:"foreignKey:UserID"`
	Describe    string    `json:"describe" gorm:"type:varchar(255);not null;comment:描述信息"`
	ReleaseTime time.Time `json:"release_time" gorm:"type:datetime;not null;comment:解封时间"`
	Grade       string    `json:"grade" gorm:"type:varchar(20);not null;comment:级别 TEMP:临时封号 FOREVER:永久封号"`
	Status      uint8     `json:"status" gorm:"type:tinyint;comment:状态 1:进行中 2:已结束"`
}

func (AccountDisable) TableName() string {
	return "sourcebuild-geo-account-disable"
}
