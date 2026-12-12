package models

import "github.com/source-build/go-fit"

type Customer struct {
	fit.Model
	CustomerID          string `json:"customer_id" gorm:"type:varchar(64);not null;uniqueIndex;comment:客户编号"`
	Name                string `json:"name" gorm:"type:varchar(128);not null;comment:客户名称"`
	CityName            string `json:"city_name" gorm:"type:varchar(32);not null;comment:城市名称"`
	CityCode            int64  `json:"city_code" gorm:"type:bigint;not null;comment:城市行政代码"`
	BaseURL             string `json:"base_url" gorm:"type:varchar(512);not null;comment:客户网站HTTPS地址"`
	APIEndpoint         string `json:"api_endpoint" gorm:"type:varchar(512);not null;default:'';comment:客户后端API基础地址可包含路径前缀"`
	Enabled             bool   `json:"enabled" gorm:"type:boolean;not null;default:true;comment:是否启用推送"`
	KeyID               string `json:"key_id" gorm:"type:varchar(64);not null;comment:当前签名密钥标识"`
	PublicKey           string `json:"public_key" gorm:"type:text;not null;comment:公钥"`
	EncryptedPrivateKey string `json:"-" gorm:"type:text;not null;comment:私钥"`
}

func (Customer) TableName() string { return "sourcebuild-geo-customer" }
