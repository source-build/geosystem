package tenantmemberreq

type QuerySubmissionOptionOptionsRequest struct {
	Type int `form:"type" json:"type" validate:"omitempty,oneof=1 2 3 4 5 6 7 8 9 10"`
}
