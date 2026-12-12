package types

type RoleAndRoleGroupRequest struct {
	Rids string `json:"rids" validate:"required"`
	Gid  uint   `json:"gid" validate:"required,min=1"`
}
