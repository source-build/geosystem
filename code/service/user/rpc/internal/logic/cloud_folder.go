package logic

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/user/common/cloudfile"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type CloudFolderLogic struct {
	userpb.UnimplementedCloudFolderServer
	svcCtx *svc.ServiceContext
}

func NewCloudFolderLogic(svcCtx *svc.ServiceContext) *CloudFolderLogic {
	return &CloudFolderLogic{svcCtx: svcCtx}
}

func (l *CloudFolderLogic) GetCloudImages(ctx context.Context, req *userpb.GetCloudImagesRequest) (*userpb.GetCloudImagesResponse, error) {
	if req.FolderId == 0 || req.Count <= 0 {
		return &userpb.GetCloudImagesResponse{Code: 0}, nil
	}

	tableName := dbtable.MySQL(models.UserCloudFolder{}.TableName())
	dirSQL := fmt.Sprintf("WITH RECURSIVE folder_tree (id,parent_id,`key`,dir_path) AS (SELECT id,parent_id,`key`,CAST(`key` AS CHAR(4096)) AS dir_path FROM %s WHERE tenant_id = ? AND user_id = ? AND parent_id = 0 AND deleted_at IS NULL UNION ALL SELECT d.id,d.parent_id,d.`key`,CONCAT(dt.dir_path,'/',d.`key`) FROM %s d JOIN folder_tree dt ON d.parent_id = dt.id WHERE d.tenant_id = ? AND d.user_id = ? AND d.deleted_at IS NULL) SELECT dir_path FROM folder_tree WHERE id = ? LIMIT 1", tableName, tableName)
	var dirPaths []string
	if err := l.svcCtx.DB.WithContext(ctx).Raw(dirSQL, req.TenantId, req.UserId, req.TenantId, req.UserId, req.FolderId).Scan(&dirPaths).Error; err != nil {
		flog.Error("[rpc] query folder dir_path failed", zap.Uint64("folder_id", req.FolderId), zap.Error(err))
		return nil, fmt.Errorf("文件夹不存在")
	}
	if len(dirPaths) == 0 || dirPaths[0] == "" {
		return nil, fmt.Errorf("文件夹不存在")
	}

	var rows []models.UserCloudFile
	if err := l.svcCtx.PG.WithContext(ctx).Scopes(cloudfile.Scope(req.TenantId, req.UserId)).
		Select("id, file_name, storage_key, file_ext, mime_type").
		Where("directory = ?", dirPaths[0]).
		Order("create_time DESC, id DESC").Limit(int(req.Count)).Find(&rows).Error; err != nil {
		flog.Error("[pg] query cloud files failed", zap.Error(err))
		return nil, fmt.Errorf("查询文件失败")
	}

	if len(rows) == 0 {
		return &userpb.GetCloudImagesResponse{Code: 0}, nil
	}

	bucket := viper.GetString("storage.s3.bucket")
	baseURL := viper.GetString("storage.s3.url")
	businessPrefix := fmt.Sprintf("cloud/%d/", req.UserId)

	images := make([]*userpb.CloudImageItem, 0, len(rows))
	for _, row := range rows {
		if !cloudfile.ValidRelativeKey(row.StorageKey) {
			continue
		}
		fullKey := path.Join(businessPrefix, row.StorageKey)
		if _, err := oss.Client.PutObjectAcl(ctx, &s3.PutObjectAclInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(fullKey),
			ACL:    s3types.ObjectCannedACLPublicRead,
		}); err != nil {
			flog.Error("[s3] 设置配图公有读失败", zap.String("key", fullKey), zap.Error(err))
			return nil, fmt.Errorf("设置配图公开访问失败")
		}

		images = append(images, &userpb.CloudImageItem{
			Id:           row.Id,
			FileName:     row.FileName,
			StorageKey:   row.StorageKey,
			PresignedUrl: baseURL + "/" + fullKey,
			FileExt:      row.FileExt,
			MimeType:     row.MimeType,
		})
	}

	return &userpb.GetCloudImagesResponse{
		Code:   0,
		Images: images,
	}, nil
}

func (l *CloudFolderLogic) GetUploadURL(ctx context.Context, req *userpb.GetUploadURLRequest) (*userpb.GetUploadURLResponse, error) {
	var us models.UserSetting
	if err := l.svcCtx.DB.WithContext(ctx).Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", req.UserId).Take(&us).Error; err != nil {
		return nil, fmt.Errorf("查询用户空间失败")
	}
	if us.CloudStorageUsed >= us.CloudStorageQuota {
		return nil, fmt.Errorf("云空间已满")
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
	default:
		objectName = nameOnly + "_" + uuidutil.GenerateShort22() + ext
	}
	prefix := fmt.Sprintf("cloud/%d/", req.UserId)
	key := path.Join(prefix, req.Directory, objectName)
	if !strings.HasPrefix(key, prefix) || !cloudfile.ValidRelativeKey(strings.TrimPrefix(key, prefix)) {
		return nil, fmt.Errorf("文件路径无效")
	}

	presignClient := s3.NewPresignClient(oss.Client)
	putObjectInput := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		ACL:    s3types.ObjectCannedACLPublicRead,
	}
	if req.ContentType != "" {
		putObjectInput.ContentType = aws.String(req.ContentType)
	}
	presignedReq, err := presignClient.PresignPutObject(ctx, putObjectInput, func(opts *s3.PresignOptions) {
		opts.Expires = 15 * time.Minute
	})
	if err != nil {
		return nil, fmt.Errorf("生成上传凭证失败")
	}

	return &userpb.GetUploadURLResponse{
		Code:       0,
		Url:        presignedReq.URL,
		Key:        key,
		ObjectName: objectName,
		AccessUrl:  viper.GetString("storage.s3.url") + "/" + key,
	}, nil
}

func (l *CloudFolderLogic) CheckCloudStorage(ctx context.Context, req *userpb.CheckCloudStorageRequest) (*userpb.CheckCloudStorageResponse, error) {
	var us models.UserSetting
	if err := l.svcCtx.DB.WithContext(ctx).Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", req.UserId).Take(&us).Error; err != nil {
		return nil, fmt.Errorf("查询用户空间失败")
	}
	return &userpb.CheckCloudStorageResponse{
		Code:       0,
		Used:       us.CloudStorageUsed,
		Quota:      us.CloudStorageQuota,
		Sufficient: us.CloudStorageUsed < us.CloudStorageQuota,
	}, nil
}

func (l *CloudFolderLogic) ChargeSiteBuildStorage(ctx context.Context, req *userpb.ChargeSiteBuildStorageRequest) (*userpb.ChargeSiteBuildStorageResponse, error) {
	if req.UserId == 0 || req.BuildId == 0 || req.SizeBytes <= 0 || req.OperationId == "" || !strings.HasPrefix(req.StorageKey, fmt.Sprintf("cloud/%d/site/", req.UserId)) {
		return nil, fmt.Errorf("站点构建产物参数无效")
	}

	resp := &userpb.ChargeSiteBuildStorageResponse{Code: 0}
	err := l.svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		var charge models.SiteBuildStorageCharge
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("operation_id = ?", req.OperationId).First(&charge).Error
		if err == nil {
			if charge.TenantId != req.TenantId || charge.UserId != uint(req.UserId) || charge.BuildId != uint(req.BuildId) || charge.StorageKey != req.StorageKey || charge.SizeBytes != req.SizeBytes {
				return fmt.Errorf("站点构建产物记账幂等键冲突")
			}
			if charge.Status != "charged" {
				return fmt.Errorf("站点构建产物已释放")
			}
			resp.AlreadyCharged = true
		} else if err == gorm.ErrRecordNotFound {
			charge = models.SiteBuildStorageCharge{
				TenantId: req.TenantId, UserId: uint(req.UserId), BuildId: uint(req.BuildId), StorageKey: req.StorageKey,
				SizeBytes: req.SizeBytes, OperationId: req.OperationId, Status: "charged",
			}
			if err = tx.Create(&charge).Error; err != nil {
				return err
			}
			result := tx.Model(&models.UserSetting{}).Scopes(scopes.WithTenant(req.TenantId)).
				Where("user_id = ? AND cloud_storage_used <= cloud_storage_quota - ?", req.UserId, req.SizeBytes).
				UpdateColumn("cloud_storage_used", gorm.Expr("cloud_storage_used + ?", req.SizeBytes))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("用户云空间容量不足或不存在")
			}
		} else {
			return err
		}

		var setting models.UserSetting
		if err = tx.Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_used").Where("user_id = ?", req.UserId).Take(&setting).Error; err != nil {
			return err
		}
		resp.Used = setting.CloudStorageUsed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (l *CloudFolderLogic) ReleaseSiteBuildStorage(ctx context.Context, req *userpb.ReleaseSiteBuildStorageRequest) (*userpb.ReleaseSiteBuildStorageResponse, error) {
	if req.UserId == 0 || req.OperationId == "" {
		return nil, fmt.Errorf("站点构建产物参数无效")
	}

	resp := &userpb.ReleaseSiteBuildStorageResponse{Code: 0}
	err := l.svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		var charge models.SiteBuildStorageCharge
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("operation_id = ?", req.OperationId).First(&charge).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := tx.Create(&models.SiteBuildStorageCharge{
					TenantId: req.TenantId, UserId: uint(req.UserId), OperationId: req.OperationId,
					Status: "released", StorageKey: "", SizeBytes: 0,
				}).Error; err != nil {
					return err
				}
				resp.AlreadyReleased = true
				return nil
			}
			return err
		}
		if charge.TenantId != req.TenantId || charge.UserId != uint(req.UserId) {
			return fmt.Errorf("站点构建产物无权释放")
		}
		if charge.Status == "released" {
			resp.AlreadyReleased = true
		} else {
			result := tx.Model(&models.UserSetting{}).Scopes(scopes.WithTenant(req.TenantId)).
				Where("user_id = ?", req.UserId).
				UpdateColumn("cloud_storage_used", gorm.Expr("GREATEST(cloud_storage_used - ?, 0)", charge.SizeBytes))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("用户空间不存在")
			}
			if err := tx.Model(&models.SiteBuildStorageCharge{}).Where("id = ? AND status = ?", charge.ID, "charged").Update("status", "released").Error; err != nil {
				return err
			}
		}

		var setting models.UserSetting
		if err := tx.Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_used").Where("user_id = ?", req.UserId).Take(&setting).Error; err != nil {
			return err
		}
		resp.Used = setting.CloudStorageUsed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (l *CloudFolderLogic) SaveCloudFile(ctx context.Context, req *userpb.SaveCloudFileRequest) (*userpb.SaveCloudFileResponse, error) {
	businessPrefix := fmt.Sprintf("cloud/%d/", req.UserId)
	storageKey, ok := strings.CutPrefix(req.Key, businessPrefix)
	if req.UserId == 0 || !ok || !cloudfile.ValidRelativeKey(storageKey) {
		return nil, fmt.Errorf("文件路径无效")
	}

	bucket := viper.GetString("storage.s3.bucket")
	headResp, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(req.Key),
	})
	if err != nil {
		return nil, fmt.Errorf("文件不存在")
	}
	fileSize := aws.ToInt64(headResp.ContentLength)

	db := l.svcCtx.DB.WithContext(ctx)
	pg := l.svcCtx.PG.WithContext(ctx)
	var us models.UserSetting
	if err = db.Scopes(scopes.WithTenant(req.TenantId)).Select("cloud_storage_quota, cloud_storage_used").Where("user_id = ?", req.UserId).Take(&us).Error; err != nil {
		return nil, fmt.Errorf("查询用户空间失败")
	}
	if us.CloudStorageUsed+fileSize > us.CloudStorageQuota {
		oss.Client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(req.Key)})
		return nil, fmt.Errorf("云空间不足")
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	fileName := path.Base(storageKey)
	fileExt := strings.TrimPrefix(path.Ext(fileName), ".")
	file := models.UserCloudFile{
		Id:         uuidutil.GenerateShort22(),
		TenantId:   req.TenantId,
		UserId:     uint(req.UserId),
		FileName:   fileName,
		Directory:  strings.TrimPrefix(path.Dir(req.Key), businessPrefix),
		FileSize:   fileSize,
		MimeType:   aws.ToString(headResp.ContentType),
		FileExt:    fileExt,
		StorageKey: storageKey,
		Bucket:     bucket,
		Acl:        "public-read",
		Etag:       strings.Trim(aws.ToString(headResp.ETag), "\""),
		UploadBy:   uint(req.UserId),
		CoverUrl:   req.CoverUrl,
		CreateTime: &now,
		UpdateTime: &now,
	}

	err = cloudfile.Save(db, pg, req.TenantId, req.UserId, fileSize, func(tx *gorm.DB) error {
		return tx.Create(&file).Error
	})
	if err != nil {
		if errors.Is(err, cloudfile.ErrOverQuota) {
			oss.Client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(req.Key)})
			return nil, fmt.Errorf("云空间不足")
		}
		return nil, err
	}

	return &userpb.SaveCloudFileResponse{
		Code:      0,
		AccessUrl: viper.GetString("storage.s3.url") + "/" + req.Key,
	}, nil
}

// GetCloudFilesByKeys 按 storage_key 批量校验文件归属；图片模式仅处理已验证的图片。
func (l *CloudFolderLogic) GetCloudFilesByKeys(ctx context.Context, req *userpb.GetCloudFilesByKeysRequest) (*userpb.GetCloudFilesByKeysResponse, error) {
	if req.ImagesOnly && (req.TenantId == "" || req.UserId == 0 || len(req.StorageKeys) > 192) {
		return nil, fmt.Errorf("图片查询请求无效")
	}
	if len(req.StorageKeys) == 0 {
		return &userpb.GetCloudFilesByKeysResponse{Code: 0, ImagesOnly: req.ImagesOnly}, nil
	}

	businessPrefix := fmt.Sprintf("cloud/%d/", req.UserId)
	keys := make([]string, len(req.StorageKeys))
	for i, k := range req.StorageKeys {
		keys[i] = strings.TrimPrefix(k, businessPrefix)
	}
	pg := l.svcCtx.PG.WithContext(ctx)
	owner := cloudfile.Scope(req.TenantId, req.UserId)
	var rows []models.UserCloudFile
	if err := pg.Scopes(owner).
		Select("id, file_name, storage_key, mime_type, acl, cover_url").
		Where("storage_key IN ?", keys).Limit(len(keys)).Find(&rows).Error; err != nil {
		flog.Error("[pg] query cloud files by keys failed", zap.Error(err))
		return nil, fmt.Errorf("查询文件失败")
	}

	if req.ImagesOnly && req.RewriteACL {
		// 必须整批确认归属及类型后才开始公开，避免混入文件时提前修改任一对象。
		matched := make(map[string]bool, len(rows))
		for _, row := range rows {
			if validCloudImageSource(row.StorageKey, row.MimeType) {
				matched[row.StorageKey] = true
			}
		}
		for _, key := range keys {
			if !matched[key] {
				return &userpb.GetCloudFilesByKeysResponse{Code: 0, ImagesOnly: true}, nil
			}
		}
	}

	bucket := viper.GetString("storage.s3.bucket")
	baseURL := viper.GetString("storage.s3.url")
	files := make([]*userpb.CloudFileItem, 0, len(rows))
	for _, row := range rows {
		if !cloudfile.ValidRelativeKey(row.StorageKey) {
			continue
		}
		fullKey := path.Join(businessPrefix, row.StorageKey)
		public := row.Acl == "public-read" || row.Acl == "public"
		if req.ImagesOnly && (!validCloudImageSource(row.StorageKey, row.MimeType) || (!req.RewriteACL && !public)) {
			continue
		}
		if req.RewriteACL && !public {
			if _, err := oss.Client.PutObjectAcl(ctx, &s3.PutObjectAclInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(fullKey),
				ACL:    s3types.ObjectCannedACLPublicRead,
			}); err != nil {
				return nil, fmt.Errorf("文件公开失败: %w", err)
			}
			if !req.ImagesOnly && row.CoverUrl != "" {
				coverKey := strings.TrimPrefix(strings.TrimPrefix(row.CoverUrl, "/"), businessPrefix)
				coverKey = path.Clean(coverKey)
				if coverKey == "." || coverKey == ".." || strings.HasPrefix(coverKey, "../") {
					return nil, fmt.Errorf("文件封面路径无效")
				}
				if _, err := oss.Client.PutObjectAcl(ctx, &s3.PutObjectAclInput{
					Bucket: aws.String(bucket),
					Key:    aws.String(path.Join(businessPrefix, coverKey)),
					ACL:    s3types.ObjectCannedACLPublicRead,
				}); err != nil {
					return nil, fmt.Errorf("文件封面公开失败: %w", err)
				}
			}
			result := pg.Model(&models.UserCloudFile{}).Scopes(owner).Where("id = ?", row.Id).
				Updates(map[string]any{"acl": "public-read", "update_time": time.Now().UTC().Truncate(time.Millisecond)})
			if result.Error != nil {
				return nil, fmt.Errorf("更新文件权限失败: %w", result.Error)
			}
			if result.RowsAffected == 0 {
				return nil, fmt.Errorf("更新文件权限失败: %w", gorm.ErrRecordNotFound)
			}
		}
		files = append(files, &userpb.CloudFileItem{
			Id:         row.Id,
			StorageKey: row.StorageKey,
			Url:        baseURL + "/" + fullKey,
			FileName:   row.FileName,
		})
	}

	return &userpb.GetCloudFilesByKeysResponse{Code: 0, Files: files, ImagesOnly: req.ImagesOnly}, nil
}

// validCloudImageSource 判断文件记录是否指向用户目录下的图片。
func validCloudImageSource(key, mimeType string) bool {
	return cloudfile.ValidRelativeKey(key) && strings.HasPrefix(strings.ToLower(strings.TrimSpace(mimeType)), "image/")
}

func (l *CloudFolderLogic) DeleteCloudFiles(ctx context.Context, req *userpb.DeleteCloudFilesRequest) (*userpb.DeleteCloudFilesResponse, error) {
	if len(req.Ids) == 0 {
		return &userpb.DeleteCloudFilesResponse{Code: 0}, nil
	}
	deleted := l.deleteCloudFiles(ctx, req.TenantId, req.UserId, req.Ids)
	return &userpb.DeleteCloudFilesResponse{Code: 0, Deleted: deleted}, nil
}

func (l *CloudFolderLogic) DeleteCloudFilesByKeys(ctx context.Context, req *userpb.DeleteCloudFilesByKeysRequest) (*userpb.DeleteCloudFilesByKeysResponse, error) {
	if len(req.Keys) == 0 {
		return &userpb.DeleteCloudFilesByKeysResponse{Code: 0}, nil
	}
	businessPrefix := fmt.Sprintf("cloud/%d/", req.UserId)
	keys := make([]string, len(req.Keys))
	for i, k := range req.Keys {
		keys[i] = strings.TrimPrefix(k, businessPrefix)
	}
	var ids []string
	if err := l.svcCtx.PG.WithContext(ctx).Model(&models.UserCloudFile{}).
		Scopes(cloudfile.Scope(req.TenantId, req.UserId)).Where("storage_key IN ?", keys).
		Pluck("id", &ids).Error; err != nil {
		flog.Error("[pg] query cloud files by keys for delete failed", zap.Error(err))
		return nil, fmt.Errorf("查询文件失败")
	}

	deleted := l.deleteCloudFiles(ctx, req.TenantId, req.UserId, ids)
	return &userpb.DeleteCloudFilesByKeysResponse{Code: 0, Deleted: deleted}, nil
}

// deleteCloudFiles 仅在元数据删除和容量释放成功后尝试清理 S3 对象。
func (l *CloudFolderLogic) deleteCloudFiles(ctx context.Context, tenantID string, userID uint64, ids []string) int32 {
	db := l.svcCtx.DB.WithContext(ctx)
	pg := l.svcCtx.PG.WithContext(ctx)
	bucket := viper.GetString("storage.s3.bucket")
	businessPrefix := fmt.Sprintf("cloud/%d/", userID)
	var deleted int32
	for _, id := range ids {
		file, err := cloudfile.Remove(db, pg, tenantID, userID, id, true)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			flog.Error("[rpc] remove cloud file failed", zap.String("id", id), zap.Error(err))
			continue
		}
		deleted++
		if !cloudfile.ValidRelativeKey(file.StorageKey) {
			continue
		}
		if _, err := oss.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(path.Join(businessPrefix, file.StorageKey)),
		}); err != nil {
			flog.Error("[s3] delete object failed", zap.String("id", id), zap.Error(err))
		}
	}
	return deleted
}

func (l *CloudFolderLogic) CopyCloudFiles(ctx context.Context, req *userpb.CopyCloudFilesRequest) (*userpb.CopyCloudFilesResponse, error) {
	if len(req.Keys) == 0 {
		return &userpb.CopyCloudFilesResponse{Code: 0}, nil
	}
	if req.FromUserId == 0 || req.ToUserId == 0 {
		return nil, fmt.Errorf("参数错误")
	}
	bucket := viper.GetString("storage.s3.bucket")
	fromPrefix := fmt.Sprintf("cloud/%d/", req.FromUserId)
	toPrefix := fmt.Sprintf("cloud/%d/", req.ToUserId)

	type copyItem struct {
		srcFull string
		dstRel  string
		size    int64
		mime    string
		ext     string
		etag    string
	}
	items := make([]copyItem, 0, len(req.Keys))
	totalSize := int64(0)
	for _, k := range req.Keys {
		if !cloudfile.ValidRelativeKey(k) {
			return nil, fmt.Errorf("源文件路径无效")
		}
		srcFull := path.Join(fromPrefix, k)
		head, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(srcFull),
		})
		if err != nil {
			return nil, fmt.Errorf("源文件不存在: %s", k)
		}
		size := aws.ToInt64(head.ContentLength)
		totalSize += size
		rel := strings.TrimPrefix(k, fromPrefix)
		ext := path.Ext(rel)
		dstFull := path.Join(toPrefix, path.Dir(rel), uuidutil.GenerateShort22()+ext)
		items = append(items, copyItem{
			srcFull: srcFull,
			dstRel:  strings.TrimPrefix(dstFull, toPrefix),
			size:    size,
			mime:    aws.ToString(head.ContentType),
			ext:     strings.TrimPrefix(ext, "."),
			etag:    strings.Trim(aws.ToString(head.ETag), "\""),
		})
	}

	files := make([]*userpb.CopyCloudFileItem, 0, len(items))
	now := time.Now().UTC().Truncate(time.Millisecond)
	db := l.svcCtx.DB.WithContext(ctx)
	pg := l.svcCtx.PG.WithContext(ctx)
	txErr := cloudfile.Save(db, pg, req.TenantId, req.ToUserId, totalSize, func(tx *gorm.DB) error {
		for _, it := range items {
			if _, err := oss.Client.CopyObject(ctx, &s3.CopyObjectInput{
				Bucket:     aws.String(bucket),
				CopySource: aws.String(bucket + "/" + it.srcFull),
				Key:        aws.String(toPrefix + it.dstRel),
				ACL:        s3types.ObjectCannedACLPublicRead,
			}); err != nil {
				return fmt.Errorf("复制失败: %w", err)
			}
			file := models.UserCloudFile{
				Id:         uuidutil.GenerateShort22(),
				TenantId:   req.TenantId,
				UserId:     uint(req.ToUserId),
				FileName:   path.Base(it.dstRel),
				Directory:  path.Dir(it.dstRel),
				FileSize:   it.size,
				MimeType:   it.mime,
				FileExt:    it.ext,
				StorageKey: it.dstRel,
				Bucket:     bucket,
				Acl:        "public-read",
				Etag:       it.etag,
				UploadBy:   uint(req.ToUserId),
				CreateTime: &now,
				UpdateTime: &now,
			}
			if err := tx.Create(&file).Error; err != nil {
				return err
			}
			files = append(files, &userpb.CopyCloudFileItem{
				SourceKey: strings.TrimPrefix(it.srcFull, fromPrefix),
				Key:       it.dstRel,
			})
		}
		return nil
	})
	if txErr != nil {
		flog.Error("[rpc] copy cloud files failed", zap.Error(txErr))
		if errors.Is(txErr, cloudfile.ErrOverQuota) {
			return nil, fmt.Errorf("云空间不足")
		}
		return nil, txErr
	}
	return &userpb.CopyCloudFilesResponse{Code: 0, Files: files}, nil
}
