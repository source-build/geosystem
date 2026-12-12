package types

type SystemRoleGroupRequest struct {
	Number   uint   `json:"number" validate:"required,min=1,max=1000000"`
	Label    string `json:"label" validate:"required,max=128"`
	Alias    string `json:"alias" validate:"required,max=128"`
	Describe string `json:"describe" validate:"max=255"`
	Status   uint8  `json:"status" validate:"required,oneof=1 2"`
}

type SystemRoleGroupListRequest struct {
	Keyword string `form:"keyword" validate:"max=128"`
}
