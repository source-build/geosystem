package tenantuserreq

type GetUserCloudUploadCredentialRequest struct {
	FileName    string `form:"file_name" validate:"required"`
	Directory   string `form:"directory" validate:"required"`
	ContentType string `form:"content_type"`
	Acl         string `form:"acl" validate:"omitempty,oneof=private public-read"`
	NameMode    int    `form:"name_mode" validate:"required,oneof=1 2 3"`
}

type SaveUserCloudFileRequest struct {
	Key      string `json:"key" validate:"required"`
	Acl      string `json:"acl" validate:"omitempty,oneof=private public-read"`
	CoverUrl string `json:"cover_url"`
}

type QueryUserCloudFileListRequest struct {
	Directory string `form:"directory" validate:"required"`
	FileName  string `form:"file_name"`
	FileExt   string `form:"file_ext"`
	MimeType  string `form:"mime_type"`
	Cursor    string `form:"cursor"`
	Limit     int    `form:"limit" validate:"omitempty,min=1,max=100"`
}
