package logic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type FileManageLogic struct {
	DB *gorm.DB // MySQL 目录表。
	PG *gorm.DB // PostgreSQL 文件登记表。
}

// GetFileList 查询文件列表（游标分页）
func (l *FileManageLogic) GetFileList(req types.GetFileListRequest) (any, error) {
	limit := req.Limit
	if limit == 0 {
		limit = 20
	}

	query := l.PG.Model(&models.FileManageRecord{}).Where(fileDirectoryPrefixSQL, literalLike(req.Directory)+"%")
	if req.FileName != "" {
		query = query.Where(`file_name ILIKE ? ESCAPE '!'`, "%"+literalLike(req.FileName)+"%")
	}
	if req.FileExt != "" {
		query = query.Where("file_ext = ?", req.FileExt)
	}
	if req.MimeType != "" {
		query = query.Where("mime_type = ?", req.MimeType)
	}
	if req.Cursor != "" {
		cursorBytes, err := base64.StdEncoding.DecodeString(req.Cursor)
		var cursor []json.RawMessage
		var created time.Time
		var id string
		if err != nil || json.Unmarshal(cursorBytes, &cursor) != nil || len(cursor) != 2 ||
			json.Unmarshal(cursor[0], &created) != nil || created.IsZero() ||
			json.Unmarshal(cursor[1], &id) != nil || id == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "无效的游标参数")
		}
		query = query.Where("(create_time, id) < (?, ?)", created, id)
	}
	var records []models.FileManageRecord
	if err := query.Select(fileManageListColumns).Order("create_time DESC, id DESC").Limit(limit + 1).Find(&records).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	var nextCursor string
	if len(records) > limit {
		records = records[:limit]
		last := records[limit-1]
		cursorBytes, _ := json.Marshal([2]any{last.CreateTime, last.Id})
		nextCursor = base64.StdEncoding.EncodeToString(cursorBytes)
	}

	list := make([]fileManageListRow, 0, len(records))
	bucket := viper.GetString("storage.s3.bucket")
	presignClient := s3.NewPresignClient(oss.Client)
	for _, record := range records {
		row := fileManageListRow{FileManageRecord: record}
		if record.Acl == "private" {
			fileBucket := record.Bucket
			if fileBucket == "" {
				fileBucket = bucket
			}
			urls, err := fileManagePrivateURLs(l.PG.Statement.Context, presignClient, fileBucket, record.StorageKey, record.CoverUrl)
			if err != nil {
				flog.Error("[s3] presign file preview failed", zap.String("id", record.Id), zap.Error(err))
			} else {
				fileURL, coverURL := urls["presigned_url"].(string), urls["presigned_cover_url"].(string)
				row.PresignedURL, row.PresignedCoverURL = &fileURL, &coverURL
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
			"base_url": viper.GetString("storage.s3.url") + "/",
		},
	}, nil
}

// GetStorageOverview 获取当前配置桶的存储概览
func (l *FileManageLogic) GetStorageOverview() (any, error) {
	bucket := viper.GetString("storage.s3.bucket")
	if bucket == "" {
		flog.Error("[storage] storage.s3.bucket is not configured")
		return fres.InternalErrResp(fres.StatusInternalErr, "存储桶配置错误")
	}

	var usage struct {
		UsedBytes int64 // 文件大小之和（字节）。
		FileCount int64 // 登记文件数量。
	}
	if err := l.PG.Model(&models.FileManageRecord{}).Where("bucket = ?", bucket).
		Select("COALESCE(SUM(file_size), 0)::bigint AS used_bytes, COUNT(*) AS file_count").Scan(&usage).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"used_bytes":  usage.UsedBytes,
			"file_count":  usage.FileCount,
			"quota_bytes": nil,
		},
	}, nil
}

// GetDirectoryList 获取目录列表
func (l *FileManageLogic) GetDirectoryList(parentId *uint) (any, error) {
	var list []models.FileDirectoryManage
	err := l.DB.Model(&models.FileDirectoryManage{}).
		Where("parent_id = ?", func() uint {
			if parentId != nil {
				return *parentId
			}
			return 0
		}()).
		Order("sort DESC, created_at ASC").
		Find(&list).Error
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}

// GetDirectoryTree 获取目录树结构
func (l *FileManageLogic) GetDirectoryTree() (any, error) {
	var rows []map[string]interface{}
	tableName := dbtable.MySQL(models.FileDirectoryManage{}.TableName())
	sql := fmt.Sprintf("WITH RECURSIVE dir_tree (id,created_at,parent_id,`key`,label,sort) AS (SELECT id,created_at,parent_id,`key`,label,sort FROM %s WHERE parent_id = 0 AND deleted_at IS NULL UNION ALL SELECT d.id,d.created_at,d.parent_id,d.`key`,d.label,d.sort FROM %s d JOIN dir_tree dt ON d.parent_id = dt.id WHERE d.deleted_at IS NULL) SELECT id,created_at,parent_id,`key`,label,sort FROM dir_tree ORDER BY sort", tableName, tableName)
	err := fit.HandleGormQueryError(l.DB.Raw(sql).Scan(&rows).Error)
	if err != nil {
		flog.Error("[mysql] query directory tree failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}

// CreateDirectory 新增目录
func (l *FileManageLogic) CreateDirectory(req types.CreateDirectoryRequest) (any, error) {
	parentId := uint(0)
	if req.ParentId != nil {
		parentId = *req.ParentId
		var count int64
		l.DB.Model(&models.FileDirectoryManage{}).Where("id = ?", parentId).Count(&count)
		if count == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级目录不存在")
		}
	}

	var count int64
	l.DB.Model(&models.FileDirectoryManage{}).Where("parent_id = ? AND `key` = ?", parentId, req.Key).Count(&count)
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "目录标识已存在")
	}
	l.DB.Model(&models.FileDirectoryManage{}).Where("parent_id = ? AND label = ?", parentId, req.Label).Count(&count)
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "目录名称已存在")
	}

	dir := models.FileDirectoryManage{
		ParentId: parentId,
		Key:      req.Key,
		Label:    req.Label,
		Sort:     req.Sort,
	}
	if err := l.DB.Create(&dir).Error; err != nil {
		flog.Error("[mysql] create directory failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: dir,
	}, nil
}

// DeleteDirectory 删除目录（递归删除所有下级）
func (l *FileManageLogic) DeleteDirectory(id uint) (any, error) {
	var dir models.FileDirectoryManage
	if err := l.DB.Select("id, parent_id, is_del").Take(&dir, id).Error; err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "目录不存在")
	}

	if env.IsProduction() && dir.ParentId == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "生产环境下不允许删除一级目录")
	}

	if dir.IsDel == 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "该目录不可删除")
	}

	tableName := dbtable.MySQL(models.FileDirectoryManage{}.TableName())
	var dirPaths []map[string]interface{}
	sql := fmt.Sprintf("WITH RECURSIVE dir_tree (id,parent_id,`key`,dir_path) AS (SELECT id,parent_id,`key`,`key` AS dir_path FROM %s WHERE parent_id = 0 AND deleted_at IS NULL UNION ALL SELECT d.id,d.parent_id,d.`key`,CONCAT(dt.dir_path,'/',d.`key`) FROM %s d JOIN dir_tree dt ON d.parent_id = dt.id WHERE d.deleted_at IS NULL),sub_tree AS (SELECT id FROM %s WHERE id = %d UNION ALL SELECT d.id FROM %s d JOIN sub_tree st ON d.parent_id = st.id) SELECT dir_path FROM dir_tree WHERE id IN (SELECT id FROM sub_tree)", tableName, tableName, tableName, id, tableName)
	err := fit.HandleGormQueryError(l.DB.Raw(sql).Scan(&dirPaths).Error)
	if err != nil {
		flog.Error("[mysql] query directory paths failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	for _, dp := range dirPaths {
		var dirPath string
		switch v := dp["dir_path"].(type) {
		case string:
			dirPath = v
		case []byte:
			dirPath = string(v)
		default:
			continue
		}
		if dirPath == "" {
			continue
		}
		var countResult int64
		if err := l.PG.Model(&models.FileManageRecord{}).
			Where(fileDirectoryPrefixSQL, literalLike(dirPath)+"%").Count(&countResult).Error; err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询目录下的文件失败", err)
		}
		if countResult > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "目录下存在文件，不允许删除")
		}
	}

	if err := l.DB.Exec(fmt.Sprintf(`
		WITH RECURSIVE dir_tree AS (
			SELECT id FROM %s WHERE id = ?
			UNION ALL
			SELECT d.id FROM %s d INNER JOIN dir_tree dt ON d.parent_id = dt.id
		)
		DELETE FROM %s WHERE id IN (SELECT id FROM dir_tree)
	`, tableName, tableName, tableName), id).Error; err != nil {
		flog.Error("[mysql] delete directory failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// EditDirectory 编辑目录
func (l *FileManageLogic) EditDirectory(req types.EditDirectoryRequest) (any, error) {
	var dir models.FileDirectoryManage
	if err := l.DB.Take(&dir, req.Id).Error; err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "目录不存在")
	}

	var count int64
	l.DB.Model(&models.FileDirectoryManage{}).Where("parent_id = ? AND label = ? AND id != ?", dir.ParentId, req.Name, req.Id).Count(&count)
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "目录名称已存在")
	}

	if err := l.DB.Model(&dir).Updates(map[string]interface{}{
		"label": req.Name,
		"sort":  req.Sort,
	}).Error; err != nil {
		flog.Error("[mysql] update directory failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "编辑成功",
		Result: dir,
	}, nil
}

// GetUploadCredential 获取上传凭证
func (l *FileManageLogic) GetUploadCredential(req types.GetUploadCredentialRequest) (any, error) {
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
	key := path.Join(req.Directory, objectName)

	presignClient := s3.NewPresignClient(oss.Client)
	putObjectInput := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		ACL:    s3types.ObjectCannedACL(req.Acl),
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

// SaveFileManage 写入文件登记信息
func (l *FileManageLogic) SaveFileManage(userId uint, req types.SaveFileManageRequest) (any, error) {
	bucket := viper.GetString("storage.s3.bucket")

	headResp, err := oss.Client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(req.Key),
	})
	if err != nil {
		flog.Error("[s3] head object failed", zap.String("key", req.Key), zap.Error(err))
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}

	_, fileName := path.Split(req.Key)
	doc := newFileManageRecord(userId, bucket, req.Key, fileName, req.Acl,
		aws.ToInt64(headResp.ContentLength), aws.ToString(headResp.ContentType), aws.ToString(headResp.ETag))
	doc.CoverUrl = req.CoverUrl
	err = l.PG.Create(&doc).Error
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "写入失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "保存成功"}, nil
}

func newFileManageRecord(userID uint, bucket, key, fileName, acl string, size int64, mimeType, etag string) models.FileManageRecord {
	now := time.Now().UTC().Truncate(time.Microsecond)
	return models.FileManageRecord{
		Id: uuidutil.GenerateShort22(), FileName: fileName, FilePath: key, Directory: path.Dir(key),
		FileSize: size, MimeType: mimeType, FileExt: strings.TrimPrefix(path.Ext(fileName), "."),
		StorageKey: key, Bucket: bucket, Acl: acl, Etag: strings.Trim(etag, `"`), UploadBy: userID,
		CreateTime: now, UpdateTime: now,
	}
}

func fileManagePrivateURLs(ctx context.Context, client *s3.PresignClient, bucket, storageKey, coverKey string) (fit.H, error) {
	urls := fit.H{"presigned_url": "", "presigned_cover_url": ""}
	for field, key := range map[string]string{"presigned_url": storageKey, "presigned_cover_url": coverKey} {
		if key == "" {
			continue
		}
		req, err := client.PresignGetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		}, func(opts *s3.PresignOptions) {
			opts.Expires = 30 * time.Minute
		})
		if err != nil {
			return nil, err
		}
		urls[field] = req.URL
	}
	return urls, nil
}

// fileManageListRow 保持文件登记字段平铺，私有文件才返回预签名字段。
type fileManageListRow struct {
	models.FileManageRecord         // 文件登记信息。
	PresignedURL            *string `json:"presigned_url,omitempty"`       // 文件预览地址，nil 表示未签发。
	PresignedCoverURL       *string `json:"presigned_cover_url,omitempty"` // 封面预览地址，nil 表示未签发。
}

const fileManageListColumns = "id, tenant_id, user_id, file_name, file_path, directory, file_size, mime_type, file_ext, storage_key, bucket, acl, etag, upload_by, upload_name, cover_url, create_time, update_time"
const fileDirectoryPrefixSQL = `directory COLLATE "C" LIKE ? ESCAPE '!'`

// literalLike 转义搜索关键词，使数据库将其作为原文匹配。
func literalLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}

// lockFileManage 锁住登记行，使同一文件的权限与删除操作在多个实例间串行。
func lockFileManage(tx *gorm.DB, id string) (models.FileManageRecord, error) {
	var record models.FileManageRecord
	if err := tx.Exec("SET LOCAL lock_timeout = '5s'").Error; err != nil {
		return record, err
	}
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, bucket, storage_key, cover_url").
		Where("id = ?", id).Take(&record).Error
	return record, err
}

// lockFileManageObjects 处理多个登记共用对象或封面的情况，并按固定顺序加锁。
func lockFileManageObjects(tx *gorm.DB, bucket, storageKey, coverKey string) ([]string, error) {
	keys := make([]string, 0, 2)
	if storageKey != "" {
		keys = append(keys, storageKey)
	}
	if coverKey != "" && coverKey != storageKey {
		keys = append(keys, coverKey)
	}
	ordered := append([]string(nil), keys...)
	sort.Strings(ordered)
	for _, key := range ordered {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "file_manage/object/"+bucket+"/"+key).Error; err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// UpdateFileManageACL 同步对象及登记记录的权限，失败时尽力恢复已改动对象。
func (l *FileManageLogic) UpdateFileManageACL(id string, req types.UpdateFileManageACLRequest) (any, error) {
	if id == "" || (req.Acl != "private" && req.Acl != "public-read") {
		return fres.ClientErrResp(fres.StatusClientErr, "文件或权限参数错误")
	}
	// 一旦开始改动对象，不因客户端断开而中止修复或失去行锁。
	ctx, cancel := context.WithTimeout(context.WithoutCancel(l.PG.Statement.Context), 45*time.Second)
	defer cancel()
	tx := l.PG.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询文件失败", tx.Error)
	}
	defer tx.Rollback()
	record, err := lockFileManage(tx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询文件失败", err)
	}
	bucket := viper.GetString("storage.s3.bucket")
	storageKey, coverKey := record.StorageKey, record.CoverUrl
	if bucket == "" || (record.Bucket != "" && record.Bucket != bucket) || storageKey == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "文件存储信息异常，无法修改权限")
	}
	if strings.HasPrefix(storageKey, desktopAssetPrefix+"/") {
		return fres.ClientErrResp(fres.StatusClientErr, "桌面端更新文件的访问权限由发布流程管理")
	}
	keys, err := lockFileManageObjects(tx, bucket, storageKey, coverKey)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "无法锁定文件，请重试", err)
	}
	objectCtx, cancelObjects := context.WithTimeout(ctx, 15*time.Second)
	defer cancelObjects()

	urls := fit.H{"presigned_url": "", "presigned_cover_url": ""}
	if req.Acl == "private" {
		urls, err = fileManagePrivateURLs(objectCtx, s3.NewPresignClient(oss.Client), bucket, storageKey, coverKey)
		if err != nil {
			flog.Error("[s3] prepare private previews failed", zap.String("id", id), zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "生成私有预览地址失败")
		}
	}

	snapshots := make([]*s3.GetObjectAclOutput, len(keys))
	for i, key := range keys {
		snapshots[i], err = oss.Client.GetObjectAcl(objectCtx, &s3.GetObjectAclInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		if err != nil || snapshots[i] == nil || snapshots[i].Owner == nil {
			flog.Error("[s3] read object ACL failed", zap.String("id", id), zap.String("key", key), zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "读取原文件权限失败")
		}
	}

	rollback := func(count int) bool {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		ok := true
		for i := count - 1; i >= 0; i-- {
			_, restoreErr := oss.Client.PutObjectAcl(rollbackCtx, &s3.PutObjectAclInput{
				Bucket: aws.String(bucket), Key: aws.String(keys[i]),
				AccessControlPolicy: &s3types.AccessControlPolicy{Owner: snapshots[i].Owner, Grants: snapshots[i].Grants},
			})
			if restoreErr != nil {
				ok = false
				flog.Error("[s3] restore file ACL failed", zap.String("id", id), zap.String("key", keys[i]), zap.Error(restoreErr))
			}
		}
		return ok
	}
	for i, key := range keys {
		_, err = oss.Client.PutObjectAcl(objectCtx, &s3.PutObjectAclInput{
			Bucket: aws.String(bucket), Key: aws.String(key), ACL: s3types.ObjectCannedACL(req.Acl),
		})
		if err != nil {
			flog.Error("[s3] change file ACL failed", zap.String("id", id), zap.String("key", key), zap.Error(err))
			if !rollback(i + 1) {
				return fres.InternalErrResp(fres.StatusInternalErr, "权限修改失败且恢复不完整，请联系管理员核对实际权限")
			}
			return fres.InternalErrResp(fres.StatusInternalErr, "权限修改失败，请重试")
		}
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	if err := tx.Model(&models.FileManageRecord{}).Where("id = ?", id).
		Updates(map[string]any{"acl": req.Acl, "update_time": now}).Error; err != nil {
		if !rollback(len(keys)) {
			return fres.InternalErrResp(fres.StatusInternalErr, "权限记录更新失败且恢复不完整，请联系管理员核对实际权限", err)
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "保存权限记录失败，请重试", err)
	}
	if err := tx.Commit().Error; err != nil {
		// 提交失败可能只是响应丢失；盲目恢复会覆盖已提交或后续的对象权限。
		return fres.InternalErrResp(fres.StatusInternalErr, "权限更新结果未确认，请联系管理员核对实际权限", err)
	}

	urls["acl"] = req.Acl
	urls["update_time"] = now.Format(time.RFC3339Nano)
	urls["id"] = id
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "权限修改成功", Result: urls}, nil
}

// DeleteFileManage 删除文件登记和对应的对象存储文件。
func (l *FileManageLogic) DeleteFileManage(id string) (any, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(l.PG.Statement.Context), 45*time.Second)
	defer cancel()
	tx := l.PG.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询文件失败", tx.Error)
	}
	defer tx.Rollback()
	record, err := lockFileManage(tx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fres.ClientErrResp(fres.StatusClientErr, "文件不存在")
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询文件失败", err)
	}
	bucket := record.Bucket
	if bucket == "" {
		bucket = viper.GetString("storage.s3.bucket")
	}
	if bucket == viper.GetString("storage.s3.bucket") && strings.HasPrefix(record.StorageKey, desktopAssetPrefix+"/") {
		return fres.ClientErrResp(fres.StatusClientErr, "桌面端更新文件仍用于版本发布，无法在文件管理中删除")
	}

	keys, err := lockFileManageObjects(tx, bucket, record.StorageKey, record.CoverUrl)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "无法锁定文件，请重试", err)
	}
	objectCtx, cancelObjects := context.WithTimeout(ctx, 20*time.Second)
	defer cancelObjects()
	for _, key := range keys {
		if err := oss.DeleteObject(objectCtx, bucket, key); err != nil {
			// 沿用原行为：对象删除失败写日志，仍清除登记信息。
			flog.Error("[s3] delete object failed", zap.String("key", key), zap.Error(err))
		}
	}
	if err := tx.Delete(&record).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "删除成功"}, nil
}
