package types

type ConfigRequest struct {
	Config map[string]interface{} `json:"config" validate:"required"`
}

type GetRemoteConfigRequest struct {
	Name string `json:"name" form:"name" validate:"required,min=1"`
}

type SaveRemoteConfigRequest struct {
	Name    string                 `json:"name" validate:"required,min=1"`
	Config  map[string]interface{} `json:"config" validate:"required"`
	ToCache bool                   `json:"to_cache"`
}
