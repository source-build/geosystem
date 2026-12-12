package models

import "time"

// SystemLog 保存由部署侧日志采集器写入的事件。
type SystemLog struct {
	Id       string    `gorm:"primaryKey;comment:日志事件标识"` // 采集器提供的唯一事件 ID。
	LoggedAt time.Time `gorm:"comment:日志事件时间"`            // 与事件文档的 @timestamp 一致。
	Source   []byte    `gorm:"type:jsonb;comment:日志事件原文"` // 保留 @timestamp、service、log 和 host 的事件文档。
}

func (SystemLog) TableName() string { return "sourcebuild-geo-system-log" }
