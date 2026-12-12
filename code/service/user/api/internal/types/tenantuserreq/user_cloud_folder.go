package tenantuserreq

type ActivateCloudStorageRequest struct {
	UseExpansionPackage bool `json:"use_expansion_package"`
}

type CreateUserCloudFolderRequest struct {
	ParentId uint   `json:"parent_id" validate:"omitempty,min=0"`
	Key      string `json:"key" validate:"required,max=128"`
	Label    string `json:"label" validate:"required,max=64"`
	Sort     int    `json:"sort"`
}

type EditUserCloudFolderRequest struct {
	Label string `json:"label" validate:"omitempty,max=64"`
	Sort  int    `json:"sort"`
}

type QueryUserCloudFolderTreeRequest struct {
	WithFileCount bool `form:"with_file_count" json:"with_file_count"`
}

type QueryUserCloudFolderListRequest struct {
	ParentId *uint `form:"parent_id" json:"parent_id"`
}
