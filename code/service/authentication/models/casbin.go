package models

type ApiRule struct {
	ID    uint   `gorm:"primaryKey;autoIncrement"`
	Ptype string `gorm:"size:50;uniqueIndex:unique_index"`
	V0    string `gorm:"size:100;uniqueIndex:unique_index"`
	V1    string `gorm:"size:100;uniqueIndex:unique_index"`
	V2    string `gorm:"size:100"`
	V3    string `gorm:"size:100;"`
	V4    string `gorm:"size:100;"`
	V5    string `gorm:"size:100;"`
}

func (ApiRule) TableName() string { return "sourcebuild-geo-api-rules" }
