package models

import (
	"github.com/source-build/go-fit"
)

func (Dict) TableName() string {
	return "sourcebuild-geo-dict"
}

type Dict struct {
	fit.Model
	Label    string `json:"label,omitempty" gorm:"type:varchar(32);not null;comment:名称"`
	Value    string `json:"value,omitempty" gorm:"type:varchar(64);not null;comment:值"`
	Remarks  string `json:"remarks,omitempty" gorm:"type:varchar(128);not null;comment:备注"`
	ParentId uint   `json:"parent_id" gorm:"type:bigint;not null;default:0;comment:父级"`
}
