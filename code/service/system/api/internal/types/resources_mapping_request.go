package types

type ResourceMappingRequest struct {
	Number    uint     `json:"number" validate:"required,min=1,max=1000000"`
	Type      int8     `json:"type" validate:"required,oneof=1 2"`
	ParentId  uint     `json:"parent_id" validate:"min=0"`
	Name      string   `json:"name" validate:"required,max=128"`
	Path      string   `json:"path" validate:"required_if=Type 2,max=512"`
	Method    []string `json:"method" validate:"required_if=Type 2"`
	RiskLevel int8     `json:"risk_level,omitempty" validate:"omitempty,oneof=0 1"`
	Describe  string   `json:"describe" validate:"max=255"`
	Status    int8     `json:"status" validate:"required_if=Type 2,oneof=0 1 2"`
}

type ResourceMappingDirRequest struct {
	Number   uint   `json:"number" validate:"required,min=1,max=1000000"`
	ParentId uint   `json:"parent_id" validate:"min=0"`
	Name     string `json:"name" validate:"required,max=128"`
	Describe string `json:"describe" validate:"max=255"`
}

type ResourceMappingListRequest struct {
	Keyword  string `json:"keyword" form:"keyword" validate:"max=255"`
	ParentId uint   `json:"parent_id" form:"parent_id" validate:"omitempty,min=0"`
}

type ResourceMappingPageRequest struct {
	PageRequest
	Keyword  string `form:"keyword" validate:"max=255"`
	ParentId uint   `form:"parent_id" validate:"omitempty,min=0"`
}
