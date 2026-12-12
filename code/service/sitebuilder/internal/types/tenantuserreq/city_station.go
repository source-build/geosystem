package tenantuserreq

import "sourcebuild.cn/code/microservices/sitebuilder/internal/cityprofile"

type CreateCityStationsRequest struct {
	Cities []CityStationInput `json:"cities" validate:"required,min=1,max=20,dive"`
}

type CityStationInput struct {
	CityCode   int64                `json:"city_code" validate:"required,gt=0"`
	CityName   string               `json:"city_name" validate:"required,max=100"`
	CitySlug   string               `json:"city_slug" validate:"required,max=40"`
	Profile    *cityprofile.Profile `json:"profile"`
	LocalFacts string               `json:"local_facts"`
}

type UpdateCityStationRequest struct {
	Profile    *cityprofile.Profile `json:"profile"`
	LocalFacts string               `json:"local_facts"`
}
