package admreq

import (
	"sourcebuild.cn/code/microservices/internal/types"
)

type QueryDeptMemberListRequest struct {
	types.PageRequest
	JobName string `form:"job_name" validate:"max=16"`
	Tel     string `form:"tel" validate:"max=22"`
	DeptId  uint   `form:"dept_id"`
}

type CommonDeptRequest struct {
	Number     uint16 `json:"number"`
	DeptName   string `json:"dept_name" validate:"required,max=32"`
	DeptNumber string `json:"dept_number"`
	Tel        string `json:"tel" validate:"max=22"`
	AdmUserId  uint   `json:"adm_user_id"`
	ParentId   uint   `json:"parent_id"`
}

type CommonDeptMemberRequest struct {
	JobName   string `json:"job_name" validate:"required,max=16"`
	JobNumber string `json:"job_number" validate:"max=128"`
	DeptId    uint   `json:"dept_id" validate:"required"`
	Gender    int    `json:"gender" validate:"oneof=0 1 2"`
	Telephone string `json:"telephone"`
	RoleAlias string `json:"role_alias" validate:"required"`

	LoginIdentifier string `json:"login_identifier" validate:"required,min=4,max=50"`
	LoginCredential string `json:"login_credential" validate:"required,min=6,max=512"`
}
