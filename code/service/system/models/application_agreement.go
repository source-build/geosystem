package models

import "github.com/source-build/go-fit"

func (ApplicationAgreement) TableName() string {
	return "sourcebuild-geo-application-agreement"
}

type ApplicationAgreement struct {
	fit.Model
	Name    string `json:"name,omitempty" gorm:"type:varchar(128);not null;comment:协议名称"`
	Key     string `json:"key,omitempty" gorm:"type:varchar(128);not null;comment:协议Key"`
	Content string `json:"content" gorm:"type:text;;comment:内容"`
}
