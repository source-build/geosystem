package tenantuserlogic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/user/common/cloudfile"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserCloudFileLogic struct {
	DB       *gorm.DB // MySQL 用户容量查询。
	PG       *gorm.DB // PostgreSQL 文件元数据查询。
	TenantId string   // 当前租户。
	UserId   uint     // 当前用户。
}

// GetUserCloudUploadCredential 获取上传凭证（并校验云空间容量）
func (l *UserCloudFileLogic) GetUserCloudUploadCredential(req tenantuserreq.GetUserCloudUploadCredentialRequest) (any, error) {
	var us models.UserSetting
	if err := fit.HandleGormQueryError(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", l.UserId).Take(&us).Error); err != nil {
		flog.Error("[mysql] query user_setting failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if us.CloudStorageUsed >= us.CloudStorageQuota {
		return fres.ClientErrResp(fres.StatusClientErr, "云空间已满，请清理或扩容")
	}

	bucket := viper.GetString("storage.s3.bucket")
	var objectName string
	ext := path.Ext(req.FileName)
	nameOnly := strings.TrimSuffix(req.FileName, ext)
	switch req.NameMode {
	case 1:
		objectName = req.FileName
	case 2:
		objectName = uuidutil.GenerateShort22() + ext
	case 3:
		objectName = nameOnly + "_" + uuidutil.GenerateShort22() + ext
	}

	prefix := fmt.Sprintf("cloud/%d/", l.UserId)
	key := path.Join(prefix, req.Directory, objectName)
	if !strings.HasPrefix(key, prefix) || !cloudfile.ValidRelativeKey(strings.TrimPrefix(key, prefix)) {
		return fres.ClientErrResp(fres.StatusClientErr, "文件路径无效")
	}

	acl := s3types.ObjectCannedACLPrivate
	if req.Acl != "" {
		acl = s3types.ObjectCannedACL(req.Acl)
	}
	presignClient := s3.NewPresignClient(oss.Client)
	putObjectInput := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		ACL:    acl,
	}
	if req.ContentType != "" {
		putObjectInput.ContentType = aws.String(req.ContentType)
	}

	presignedReq, err := presignClient.PresignPutObject(context.Background(), putObjectInput, func(opts *s3.PresignOptions) {
		opts.Expires = 15 * time.Minute
	})
	if err != nil {
		flog.Error("[s3] presign put object failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取上传凭证失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "获取成功",
		Result: fit.H{
			"url":         presignedReq.URL,
			"key":         key,
			"object_name": objectName,
		},
	}, nil
}

// SaveUserCloudFile 写入文件记录（HeadObject获取元信息 + 超容删S3 + 写入 PostgreSQL + 累加已用）
func (l *UserCloudFileLogic) SaveUserCloudFile(req tenantuserreq.SaveUserCloudFileRequest) (any, error) {
	bucket := viper.GetString("storage.s3.bucket")
	businessPrefix := fmt.Sprintf("cloud/%d/", l.UserId)
	storageKey := strings.TrimPrefix(req.Key, businessPrefix)
	if !strings.HasPrefix(req.Key, businessPrefix) || !cloudfile.ValidRelativeKey(storageKey) {
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}

	headResp, err := oss.Client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(req.Key),
	})
	if err != nil {
		flog.Error("[s3] head object failed", zap.String("key", req.Key), zap.Error(err))
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}

	fileSize := aws.ToInt64(headResp.ContentLength)

	var us models.UserSetting
	if err = fit.HandleGormQueryError(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", l.UserId).Take(&us).Error); err != nil {
		flog.Error("query user_setting failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if fileSize > us.CloudStorageQuota-us.CloudStorageUsed {
		_, delErr := oss.Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(req.Key),
		})
		if delErr != nil {
			flog.Error("[s3] delete over-quota object failed", zap.String("key", req.Key), zap.Error(delErr))
		}
		return fres.ClientErrResp(fres.StatusClientErr, "云空间不足，请清理或扩容")
	}

	acl := req.Acl
	if acl == "" {
		acl = "private"
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	_, fileName := path.Split(req.Key)
	fileExt := strings.TrimPrefix(path.Ext(fileName), ".")
	directory := strings.TrimPrefix(path.Dir(req.Key), businessPrefix)
	file := models.UserCloudFile{
		Id:         uuidutil.GenerateShort22(),
		TenantId:   l.TenantId,
		UserId:     l.UserId,
		FileName:   fileName,
		Directory:  directory,
		FileSize:   fileSize,
		MimeType:   aws.ToString(headResp.ContentType),
		FileExt:    fileExt,
		StorageKey: storageKey,
		Bucket:     bucket,
		Acl:        acl,
		Etag:       strings.Trim(aws.ToString(headResp.ETag), "\""),
		UploadBy:   l.UserId,
		CoverUrl:   req.CoverUrl,
		CreateTime: &now,
		UpdateTime: &now,
	}

	txErr := cloudfile.Save(l.DB, l.PG, l.TenantId, uint64(l.UserId), fileSize, func(tx *gorm.DB) error {
		return tx.Create(&file).Error
	})
	if txErr != nil {
		if errors.Is(txErr, cloudfile.ErrOverQuota) {
			_, delErr := oss.Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(req.Key),
			})
			if delErr != nil {
				flog.Error("[s3] delete over-quota object failed", zap.String("key", req.Key), zap.Error(delErr))
			}
			return fres.ClientErrResp(fres.StatusClientErr, "云空间不足，请清理或扩容")
		}
		flog.Error("[save] save user_cloud_file failed", zap.Error(txErr))
		return fres.InternalErrResp(fres.StatusInternalErr, "写入失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "保存成功",
	}, nil
}

// userCloudFileListRow 保留原文件字段并附加对象访问地址。
type userCloudFileListRow struct {
	models.UserCloudFile        // 文件元数据。
	PresignedURL         string `json:"presigned_url,omitempty"`     // 私有文件的临时下载地址。
	CoverPreviewURL      string `json:"cover_preview_url,omitempty"` // 封面的公开或临时预览地址。
}

// UserCloudFileList 按创建时间和 ID 倒序分页，私有文件生成预签名地址。
func (l *UserCloudFileLogic) UserCloudFileList(req tenantuserreq.QueryUserCloudFileListRequest) (any, error) {
	limit := req.Limit
	if limit == 0 {
		limit = 20
	}

	query := l.PG.Model(&models.UserCloudFile{}).Scopes(cloudfile.Scope(l.TenantId, uint64(l.UserId))).
		Where("directory LIKE ? ESCAPE '!'", cloudfile.EscapeLike(req.Directory)+"%")
	if req.FileName != "" {
		// 以字母和数字拆分查询文本，按词 OR 匹配；子串匹配支持无空格的中文文件名。
		terms := strings.FieldsFunc(req.FileName, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
		if len(terms) == 0 {
			query = query.Where("FALSE")
		} else {
			var conditions []string
			var patterns []any
			for _, term := range terms {
				conditions = append(conditions, "file_name ILIKE ? ESCAPE '!'")
				patterns = append(patterns, "%"+cloudfile.EscapeLike(term)+"%")
			}
			query = query.Where("("+strings.Join(conditions, " OR ")+")", patterns...)
		}
	}
	if req.FileExt != "" {
		query = query.Where("file_ext = ?", req.FileExt)
	}
	if req.MimeType != "" {
		query = query.Where("mime_type = ?", req.MimeType)
	}
	if req.Cursor != "" {
		created, id, err := decodeUserCloudFileCursor(req.Cursor)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, "无效的游标参数")
		}
		query = query.Where("(create_time, id) < (?, ?)", created, id)
	}

	var files []models.UserCloudFile
	if err := query.Select("id, tenant_id, user_id, file_name, directory, file_size, mime_type, file_ext, storage_key, bucket, acl, etag, upload_by, upload_name, cover_url, create_time, update_time").
		Order("create_time DESC, id DESC").Limit(limit + 1).Find(&files).Error; err != nil {
		flog.Error("[pg] query user_cloud_file failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}

	var nextCursor string
	if len(files) > limit {
		files = files[:limit]
		last := files[limit-1]
		// 以最后一条已返回的记录为基准，不跳过用来判断是否有下一页的记录。
		cursorBytes, _ := json.Marshal([]any{last.CreateTime.UnixMilli(), last.Id})
		nextCursor = base64.StdEncoding.EncodeToString(cursorBytes)
	}

	bucket := viper.GetString("storage.s3.bucket")
	presignClient := s3.NewPresignClient(oss.Client)
	cloudPrefix := fmt.Sprintf("cloud/%d/", l.UserId)
	list := make([]userCloudFileListRow, 0, len(files))
	for _, file := range files {
		row := userCloudFileListRow{UserCloudFile: file}
		public := file.Acl == "public-read" || file.Acl == "public"
		if cloudfile.ValidRelativeKey(file.StorageKey) && !public {
			if signed, err := presignClient.PresignGetObject(context.Background(), &s3.GetObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(cloudPrefix + file.StorageKey),
			}, func(opts *s3.PresignOptions) { opts.Expires = 30 * time.Minute }); err == nil {
				row.PresignedURL = signed.URL
			}
		}
		if coverKey := cloudCoverKey(file.CoverUrl, cloudPrefix); coverKey != "" {
			if public {
				row.CoverPreviewURL = viper.GetString("storage.s3.url") + "/" + coverKey
			} else if signed, err := presignClient.PresignGetObject(context.Background(), &s3.GetObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(coverKey),
			}, func(opts *s3.PresignOptions) { opts.Expires = 30 * time.Minute }); err == nil {
				row.CoverPreviewURL = signed.URL
			}
		}
		list = append(list, row)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows":     list,
			"cursor":   nextCursor,
			"base_url": strings.TrimSuffix(viper.GetString("storage.s3.url"), "/") + "/" + cloudPrefix,
		},
	}, nil
}

// decodeUserCloudFileCursor 兼容原先使用的 [epoch_millis, id] Base64 游标。
func decodeUserCloudFileCursor(cursor string) (time.Time, string, error) {
	raw, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, "", err
	}
	var sortValues []json.RawMessage
	var millis *int64
	var id string
	if json.Unmarshal(raw, &sortValues) != nil || len(sortValues) != 2 ||
		json.Unmarshal(sortValues[0], &millis) != nil || millis == nil ||
		json.Unmarshal(sortValues[1], &id) != nil || id == "" {
		return time.Time{}, "", errors.New("invalid cloud file cursor")
	}
	created := time.UnixMilli(*millis).UTC()
	if created.Year() < 1 || created.Year() > 9999 {
		return time.Time{}, "", errors.New("invalid cloud file cursor time")
	}
	return created, id, nil
}

// cloudCoverKey 接受历史相对路径或带当前用户目录前缀的封面路径。
func cloudCoverKey(coverURL, cloudPrefix string) string {
	key := strings.TrimPrefix(strings.TrimPrefix(coverURL, "/"), cloudPrefix)
	if !cloudfile.ValidRelativeKey(key) {
		return ""
	}
	return cloudPrefix + key
}

// DeleteUserCloudFile 删除文件记录、释放容量并清理 S3 对象和封面。
func (l *UserCloudFileLogic) DeleteUserCloudFile(id string) (any, error) {
	file, err := cloudfile.Remove(l.DB, l.PG, l.TenantId, uint64(l.UserId), id, false)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}
	if err != nil {
		flog.Error("[pg] delete user_cloud_file failed", zap.String("id", id), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败", err)
	}

	bucket := viper.GetString("storage.s3.bucket")
	cloudPrefix := fmt.Sprintf("cloud/%d/", l.UserId)
	deleteObject := func(key string) {
		if _, err := oss.Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		}); err != nil {
			flog.Error("[s3] delete object failed", zap.String("key", key), zap.Error(err))
		}
	}
	if cloudfile.ValidRelativeKey(file.StorageKey) {
		deleteObject(cloudPrefix + file.StorageKey)
	}
	if coverKey := cloudCoverKey(file.CoverUrl, cloudPrefix); coverKey != "" {
		deleteObject(coverKey)
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "删除成功"}, nil
}

// UserCloudSpace 查询云空间信息（容量/已用）
func (l *UserCloudFileLogic) UserCloudSpace() (any, error) {
	var us models.UserSetting
	if err := fit.HandleGormQueryError(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", l.UserId).Take(&us).Error); err != nil {
		flog.Error("[mysql] query user_setting failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"quota": us.CloudStorageQuota,
			"used":  us.CloudStorageUsed,
		},
	}, nil
}
