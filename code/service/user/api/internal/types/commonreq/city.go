package commonreq

type OpenCityListRequest struct {
	Name    string `form:"name" validate:"max=32"`
	Code    int64  `form:"code"`
	Initial string `form:"initial" validate:"max=1"`
}
