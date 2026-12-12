package types

type GetFileListRequest struct {
	Directory string `form:"directory" validate:"required"`
	FileName  string `form:"file_name"`
	FileExt   string `form:"file_ext"`
	MimeType  string `form:"mime_type"`
	Cursor    string `form:"cursor"`
	Limit     int    `form:"limit" validate:"omitempty,min=1,max=100"`
}

type CreateDirectoryRequest struct {
	ParentId *uint  `form:"parent_id" json:"parent_id"`
	Label    string `form:"label" json:"label" validate:"required"`
	Key      string `form:"key" json:"key" validate:"required"`
	Sort     int    `form:"sort" json:"sort"`
}

type EditDirectoryRequest struct {
	Id   uint   `form:"id" json:"id" validate:"required"`
	Name string `form:"name" json:"name" validate:"required"`
	Sort int    `form:"sort" json:"sort"`
}

type GetUploadCredentialRequest struct {
	FileName    string `form:"file_name" validate:"required"`
	Directory   string `form:"directory" validate:"required"`
	ContentType string `form:"content_type"`
	Acl         string `form:"acl" validate:"required,oneof=private public-read"`
	NameMode    int    `form:"name_mode" validate:"required,oneof=1 2 3"`
}

type UpdateFileManageACLRequest struct {
	Acl string `form:"acl" json:"acl" validate:"required,oneof=private public-read"`
}

type SaveFileManageRequest struct {
	Key      string `form:"key" json:"key" validate:"required"`
	Acl      string `form:"acl" json:"acl" validate:"required,oneof=private public-read"`
	CoverUrl string `form:"cover_url" json:"cover_url"`
}
