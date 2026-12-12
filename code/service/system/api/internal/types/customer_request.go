package types

import "sourcebuild.cn/code/microservices/internal/types"

type CreateCustomerRequest struct {
	CustomerID  string `form:"customer_id" json:"customer_id" validate:"required,max=64"`
	Name        string `form:"name" json:"name" validate:"required,max=128"`
	CityName    string `form:"city_name" json:"city_name" validate:"required,max=32"`
	CityCode    int64  `form:"city_code" json:"city_code" validate:"required,gt=0"`
	BaseURL     string `form:"base_url" json:"base_url" validate:"required,max=512"`
	APIEndpoint string `form:"api_endpoint" json:"api_endpoint" validate:"required,max=512"`
}

type EditCustomerRequest struct {
	Name        string `form:"name" json:"name" validate:"required,max=128"`
	CityName    string `form:"city_name" json:"city_name" validate:"required,max=32"`
	CityCode    int64  `form:"city_code" json:"city_code" validate:"required,gt=0"`
	BaseURL     string `form:"base_url" json:"base_url" validate:"required,max=512"`
	APIEndpoint string `form:"api_endpoint" json:"api_endpoint" validate:"required,max=512"`
	Enabled     *bool  `form:"enabled" json:"enabled" validate:"required"`
}

type CustomerListRequest struct {
	types.PageRequest
	Keyword string `form:"keyword" validate:"max=128"`
}
