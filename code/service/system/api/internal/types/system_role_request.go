package types

type SystemRoleRequest struct {
	Number   uint   `json:"number" validate:"required,min=1,max=1000000"`
	Label    string `json:"label" validate:"required,max=128"`
	Alias    string `json:"alias" validate:"required,max=128"`
	Describe string `json:"describe" validate:"max=255"`
	ParentId uint   `json:"parent_id" validate:"min=0"`
	Status   uint8  `json:"status" validate:"required,oneof=1 2"`
	RoleType uint8  `json:"role_type" validate:"required,oneof=1"`
}

type SystemRoleListRequest struct {
	Keyword  string `form:"keyword" validate:"max=128"`
	ParentId uint   `form:"parent_id" validate:"omitempty,min=0"`
}

type SystemRolePermissionsRequest struct {
	RoleName string `form:"role_name" validate:"required,max=128"`
}

type SystemRoleAssignPermissionsRequest struct {
	RoleName      string   `json:"role_name" validate:"required,max=128"`
	ResourceNames []string `json:"resource_names" validate:"required,min=1,max=100"`
}

type SystemRoleRemovePermissionsRequest struct {
	RoleName      string   `json:"role_name" validate:"required,max=128"`
	ResourceNames []string `json:"resource_names" validate:"required,min=1,max=100"`
}
