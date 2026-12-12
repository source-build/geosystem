package types

type RoleInheritanceRequest struct {
	ChildRole  string `json:"child_role" validate:"required,max=128"`
	ParentRole string `json:"parent_role" validate:"required,max=128"`
}
