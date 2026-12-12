package models

import "time"

// UserCloudFile 保存用户云空间的对象元数据，不包含文件内容。
type UserCloudFile struct {
	Id         string     `json:"id,omitempty" gorm:"column:id;primaryKey;comment:文件ID"` // 文件 ID。
	TenantId   string     `json:"tenant_id,omitempty" gorm:"comment:租户ID"`               // 所属租户。
	UserId     uint       `json:"user_id,omitempty" gorm:"comment:用户ID"`                 // 文件所属用户。
	FileName   string     `json:"file_name,omitempty" gorm:"comment:文件名称"`               // 对象文件名。
	Directory  string     `json:"directory,omitempty" gorm:"comment:目录路径"`               // 云空间内目录路径。
	FileSize   int64      `json:"file_size,omitempty" gorm:"comment:文件大小"`               // 文件大小，单位为字节。
	MimeType   string     `json:"mime_type,omitempty" gorm:"comment:媒体类型"`               // S3 返回的 MIME 类型。
	FileExt    string     `json:"file_ext,omitempty" gorm:"comment:文件扩展名"`               // 文件扩展名，不含点。
	StorageKey string     `json:"storage_key,omitempty" gorm:"comment:存储键"`              // 相对于用户云空间的对象键。
	Bucket     string     `json:"bucket,omitempty" gorm:"comment:存储桶"`                   // 对象所在的 S3 存储桶。
	Acl        string     `json:"acl,omitempty" gorm:"comment:访问权限"`                     // 对象访问权限，例如 private 或 public-read。
	Etag       string     `json:"etag,omitempty" gorm:"comment:对象ETag"`                  // S3 返回的 ETag，不含引号。
	UploadBy   uint       `json:"upload_by,omitempty" gorm:"comment:上传人"`                // 上传用户 ID。
	UploadName string     `json:"upload_name,omitempty" gorm:"comment:原始上传名"`            // 可选的原始上传文件名。
	CoverUrl   string     `json:"cover_url,omitempty" gorm:"comment:封面路径"`               // 可选的封面对象路径。
	CreateTime *time.Time `json:"create_time,omitempty" gorm:"comment:创建时间"`             // 创建时间，精确到毫秒。
	UpdateTime *time.Time `json:"update_time,omitempty" gorm:"comment:更新时间"`             // 更新时间，精确到毫秒。
}

func (UserCloudFile) TableName() string { return "sourcebuild-geo-user-cloud-file" }
