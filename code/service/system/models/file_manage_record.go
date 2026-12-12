package models

import "time"

// FileManageRecord 保存对象存储文件的登记信息，JSON 字段沿用原接口。
type FileManageRecord struct {
	Id         string    `json:"id,omitempty" gorm:"primaryKey;comment:文件登记标识"` // 文件登记标识。
	TenantId   string    `json:"tenant_id,omitempty" gorm:"comment:租户标识"`       // 租户标识，空表示未登记。
	UserId     uint      `json:"user_id,omitempty" gorm:"comment:关联用户ID"`       // 关联用户 ID，0 表示未登记。
	FileName   string    `json:"file_name,omitempty" gorm:"comment:文件名"`        // 显示文件名。
	FilePath   string    `json:"file_path,omitempty" gorm:"comment:文件路径"`       // 文件路径。
	Directory  string    `json:"directory,omitempty" gorm:"comment:所在目录"`       // 所在目录。
	FileSize   int64     `json:"file_size,omitempty" gorm:"comment:文件大小（字节）"`   // 文件大小（字节）。
	MimeType   string    `json:"mime_type,omitempty" gorm:"comment:MIME类型"`     // 对象 MIME 类型。
	FileExt    string    `json:"file_ext,omitempty" gorm:"comment:文件扩展名"`       // 不含点号的扩展名。
	StorageKey string    `json:"storage_key,omitempty" gorm:"comment:对象键"`      // 对象存储键。
	Bucket     string    `json:"bucket,omitempty" gorm:"comment:对象存储桶"`         // 对象存储桶，空时沿用当前配置。
	Acl        string    `json:"acl,omitempty" gorm:"comment:对象访问权限"`           // 对象访问权限（private 或 public-read）。
	Etag       string    `json:"etag,omitempty" gorm:"comment:对象ETag"`          // 不含引号的对象 ETag。
	UploadBy   uint      `json:"upload_by,omitempty" gorm:"comment:上传用户ID"`     // 上传用户 ID，0 表示未登记。
	UploadName string    `json:"upload_name,omitempty" gorm:"comment:上传人名称"`    // 上传人名称，空表示未登记。
	CoverUrl   string    `json:"cover_url,omitempty" gorm:"comment:封面对象键"`      // 封面对象键，空表示无封面。
	CreateTime time.Time `json:"create_time" gorm:"comment:登记时间"`               // 首次登记时间。
	UpdateTime time.Time `json:"update_time" gorm:"comment:最后修改时间"`             // 最后修改时间。
}

func (FileManageRecord) TableName() string { return "sourcebuild-geo-file-manage" }
