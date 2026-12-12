package types

type CommonDictRequest struct {
	Label    string `form:"label" validate:"required,max=32"`
	Value    string `form:"value" validate:"required,max=64"`
	Remarks  string `form:"remarks"`
	ParentId uint   `json:"parent_id"`
}

type QueryDictListRequest struct {
	PageRequest
	Keyword string `form:"keyword"`
}

type QueryDictValueListRequest struct {
	Keyword  string `form:"keyword"`
	ParentId uint   `form:"parent_id" validate:"required,min=1"`
}

type RootDeleteDictRequest struct {
	Id uint `form:"id" validate:"required,min=1"`
}

type GetDictByKeyRequest struct {
	Key string `form:"key" validate:"required"`
}
