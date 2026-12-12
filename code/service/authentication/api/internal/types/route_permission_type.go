package types

type AddPolicyRequest struct {
	Sub string `json:"sub" validate:"required"`
	Obj uint   `json:"obj" validate:"required,min=1"`
}

type DeletePolicyRequest struct {
	Sub string `json:"sub" validate:"required"`
	Obj string `json:"obj" validate:"required"`
	Act string `json:"act" validate:"required"`
}

type CommonResourceRequest struct {
	Resource string `json:"resource" validate:"required,max=255"`
	Describe string `json:"describe"`
	Methods  string `json:"methods"`
	Type     uint8  `json:"type"`
	ParentId uint   `json:"parent_id"`
	Mode     uint8  `json:"mode" validate:"required,oneof=1 2"`
}

type CommonUserGroupingPolicyRequest struct {
	Id    uint     `json:"id" form:"id" validate:"required,min=1"`
	Roles []string `json:"roles" form:"roles" validate:"required"`
}

type RemoveUserGroupingPolicyRequest struct {
	Id       uint     `json:"id" form:"id" validate:"required,min=1"`
	OldRoles []string `json:"old_roles" form:"old_roles" validate:"required"`
	NewRoles []string `json:"new_roles" form:"new_roles" validate:"required"`
}

type UpdateDescribeRequest struct {
	Describe string `json:"describe" validate:"required,max=255"`
}

type UpdateResourceRequest struct {
	Resource string `json:"resource" validate:"required,max=255"`
}
