package tenantuserlogic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

type contentMediaOperation struct {
	OperationID string `json:"operation_id"`
	StorageKey  string `json:"storage_key"`
}

type contentMediaRun struct {
	model      any
	id         uint
	projectID  uint
	token      string
	operations []contentMediaOperation
}

func contentMediaToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (l *SiteLogic) contentCloudKeys(keys []string) (map[string]string, error) {
	if len(keys) > 50 {
		return nil, contentInvalid("单次内容最多使用50个素材")
	}
	clean := make([]string, 0, len(keys))
	seen := map[string]bool{}
	for _, key := range keys {
		if key == "" {
			continue
		}
		key = strings.TrimPrefix(key, fmt.Sprintf("cloud/%d/", l.UserId))
		if strings.HasPrefix(key, "cloud/") || strings.ContainsAny(key, "\\?#\r\n\t") || strings.HasPrefix(key, "/") || path.Clean(key) != key || key == "." || strings.HasPrefix(key, "../") {
			return nil, contentInvalid("云素材路径无效")
		}
		if !seen[key] {
			clean = append(clean, key)
			seen[key] = true
		}
	}
	if len(clean) == 0 {
		return map[string]string{}, nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(l.Ctx, time.Minute)
	defer cancel()
	resp, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(ctx, &userpb.GetCloudFilesByKeysRequest{UserId: uint64(l.UserId), TenantId: l.TenantId, StorageKeys: clean})
	if err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, contentInvalid("云素材查询失败")
	}
	out := map[string]string{}
	for _, file := range resp.Files {
		if seen[file.StorageKey] {
			out[file.StorageKey] = fmt.Sprintf("cloud/%d/%s", l.UserId, file.StorageKey)
		}
	}
	if len(out) != len(clean) {
		return nil, contentInvalid("部分素材不存在或不属于当前用户")
	}
	return out, nil
}

func (l *SiteLogic) copyContentImage(run *contentMediaRun, key string) (string, error) {
	return l.copyContentMedia(run, key, false)
}

func (l *SiteLogic) copyContentVideo(run *contentMediaRun, key string) (string, error) {
	return l.copyContentMedia(run, key, true)
}

func (l *SiteLogic) copyContentMedia(run *contentMediaRun, key string, video bool) (string, error) {
	if key == "" {
		return "", nil
	}
	baseURL := strings.TrimSuffix(viper.GetString("storage.s3.url"), "/")
	publicBase, parseErr := url.Parse(baseURL)
	if parseErr != nil || publicBase == nil || (publicBase.Scheme != "https" && publicBase.Scheme != "http") || publicBase.Hostname() == "" || publicBase.User != nil || publicBase.Opaque != "" || publicBase.RawQuery != "" || publicBase.Fragment != "" {
		return "", fmt.Errorf("内容素材公开地址配置无效")
	}
	key = strings.TrimPrefix(key, fmt.Sprintf("cloud/%d/", l.UserId))
	files, err := l.contentCloudKeys([]string{key})
	if err != nil {
		return "", err
	}
	src := files[key]
	timeout := time.Minute
	if video {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	bucket := viper.GetString("storage.s3.bucket")
	head, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(src)})
	if err != nil {
		return "", err
	}
	limit := int64(20 << 20)
	if video {
		limit = 200 << 20
	}
	if aws.ToInt64(head.ContentLength) <= 0 || aws.ToInt64(head.ContentLength) > limit {
		if video {
			return "", contentInvalid("内容视频必须在200MB以内")
		}
		return "", contentInvalid("内容图片必须在20MB以内")
	}
	if aws.ToString(head.ETag) == "" {
		return "", fmt.Errorf("内容素材缺少对象校验标识")
	}
	mime, ext := "video/mp4", ".mp4"
	if video {
		contentType := strings.TrimSpace(strings.SplitN(aws.ToString(head.ContentType), ";", 2)[0])
		if strings.EqualFold(contentType, "video/webm") || strings.EqualFold(path.Ext(src), ".webm") {
			mime, ext = "video/webm", ".webm"
		}
	} else {
		probe, err := oss.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(src), Range: aws.String("bytes=0-511"), IfMatch: head.ETag})
		if err != nil {
			return "", err
		}
		prefix, readErr := io.ReadAll(io.LimitReader(probe.Body, 512))
		_ = probe.Body.Close()
		if readErr != nil {
			return "", readErr
		}
		mime = http.DetectContentType(prefix)
		allowed := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp"}
		ext = allowed[mime]
		if ext == "" {
			return "", contentInvalid("内容图片必须是真实JPEG、PNG、GIF或WebP图片")
		}
	}
	sum := sha256.Sum256([]byte(src))
	dst := fmt.Sprintf("cloud/%d/site/%d/content/%s/%s%s", l.UserId, run.projectID, run.token, hex.EncodeToString(sum[:]), ext)
	operationID := "site-content:" + run.token + ":" + hex.EncodeToString(sum[:])
	run.operations = append(run.operations, contentMediaOperation{OperationID: operationID, StorageKey: dst})
	payload, err := json.Marshal(run.operations)
	if err != nil {
		return "", err
	}
	update := l.contentOwned(l.PG, run.model, run.projectID).Where("id = ? AND media_state = 'preparing' AND media_operation_id = ?", run.id, run.token).Updates(map[string]any{"media_operations": string(payload)})
	if err := fit.HandleGormQueryError(update.Error); err != nil {
		return "", err
	}
	if update.RowsAffected != 1 {
		return "", contentInvalid("素材操作状态已变化")
	}
	copySource := (&url.URL{Path: bucket + "/" + src}).EscapedPath()
	if _, err := oss.Client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String(bucket), CopySource: aws.String(copySource), CopySourceIfMatch: head.ETag, Key: aws.String(dst), ACL: s3types.ObjectCannedACLPublicRead, MetadataDirective: s3types.MetadataDirectiveReplace, ContentType: aws.String(mime)}); err != nil {
		return "", err
	}
	copied, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(dst)})
	if err != nil {
		return "", err
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return "", err
	}
	charged, err := userpb.NewCloudFolderClient(conn).ChargeSiteContentStorage(ctx, &userpb.ChargeSiteContentStorageRequest{UserId: uint64(l.UserId), TenantId: l.TenantId, ProjectId: uint64(run.projectID), StorageKey: dst, SizeBytes: aws.ToInt64(copied.ContentLength), OperationId: operationID})
	if err != nil {
		return "", err
	}
	if charged.Code != 0 {
		return "", fmt.Errorf("内容素材容量记账失败")
	}
	return baseURL + "/" + dst, nil
}

func (l *SiteLogic) markContentMediaFailed(run *contentMediaRun) {
	_ = fit.HandleGormQueryError(l.contentOwned(l.PG.WithContext(context.Background()), run.model, run.projectID).Where("id = ? AND media_operation_id = ? AND media_state = 'preparing'", run.id, run.token).Update("media_state", "cleanup_pending").Error)
}

func (l *SiteLogic) recoverContentMedia(model any, id, projectID uint) error {
	var state struct {
		ID               uint
		MediaState       string
		MediaOperationID string
		MediaOperations  string
		UpdatedAt        time.Time
	}
	var claimed bool
	cleanupToken, err := contentMediaToken()
	if err != nil {
		return err
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, projectID); err != nil {
			return err
		}
		result, err := fit.HandleGormQueryErrorFromTx(l.contentOwned(tx, model, projectID).Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, media_state, media_operation_id, media_operations, updated_at").Where("id = ?", id).Take(&state))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 {
			return contentMissing("内容记录不存在")
		}
		if state.MediaState == "idle" {
			return nil
		}
		if state.MediaState == "preparing" && state.UpdatedAt.After(time.Now().Add(-10*time.Minute)) {
			return contentInvalid("素材正在处理中，请稍后重试")
		}
		if state.MediaState != "preparing" && state.MediaState != "cleanup_pending" {
			return contentInvalid("素材状态异常")
		}
		claimed = true
		return fit.HandleGormQueryError(l.contentOwned(tx, model, projectID).Where("id = ?", id).Updates(map[string]any{"media_state": "preparing", "media_operation_id": cleanupToken}).Error)
	})
	if err != nil || !claimed {
		return err
	}
	var operations []contentMediaOperation
	if err := json.Unmarshal([]byte(state.MediaOperations), &operations); err != nil {
		return err
	}
	run := &contentMediaRun{model: model, id: id, projectID: projectID, token: cleanupToken}
	defer func() {
		if err != nil {
			l.markContentMediaFailed(run)
		}
	}()
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	for _, operation := range operations {
		parts := strings.Split(operation.OperationID, ":")
		if len(parts) != 3 || parts[0] != "site-content" || len(parts[1]) != 32 || len(parts[2]) != 64 {
			err = fmt.Errorf("内容补偿操作ID异常")
			return err
		}
		if _, decodeErr := hex.DecodeString(parts[1] + parts[2]); decodeErr != nil {
			err = fmt.Errorf("内容补偿操作ID异常")
			return err
		}
		prefix := fmt.Sprintf("cloud/%d/site/%d/content/%s/", l.UserId, projectID, parts[1])
		if !strings.HasPrefix(operation.StorageKey, prefix+parts[2]+".") || path.Clean(operation.StorageKey) != operation.StorageKey {
			err = fmt.Errorf("内容补偿路径异常")
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		err = oss.DeleteObject(ctx, viper.GetString("storage.s3.bucket"), operation.StorageKey)
		if err == nil {
			var released *userpb.ReleaseSiteBuildStorageResponse
			released, err = userpb.NewCloudFolderClient(conn).ReleaseSiteContentStorage(ctx, &userpb.ReleaseSiteBuildStorageRequest{UserId: uint64(l.UserId), TenantId: l.TenantId, OperationId: operation.OperationID})
			if err == nil && released.Code != 0 {
				err = fmt.Errorf("内容素材容量释放失败")
			}
		}
		cancel()
		if err != nil {
			return err
		}
	}
	update := l.contentOwned(l.PG, model, projectID).Where("id = ? AND media_operation_id = ?", id, cleanupToken).Updates(map[string]any{"media_state": "idle", "media_operations": "[]", "media_operation_id": ""})
	err = fit.HandleGormQueryError(update.Error)
	if err == nil && update.RowsAffected != 1 {
		err = contentInvalid("素材补偿状态已变化")
	}
	return err
}

func (l *SiteLogic) contentCloudImageKey(value string) (string, error) {
	var key string
	if strings.HasPrefix(value, "cloud://") {
		var err error
		key, err = url.PathUnescape(strings.TrimPrefix(value, "cloud://"))
		if err != nil {
			return "", contentInvalid("正文图片路径无效")
		}
	} else {
		base, err := url.Parse(strings.TrimSuffix(viper.GetString("storage.s3.url"), "/"))
		if err != nil || base == nil || (base.Scheme != "http" && base.Scheme != "https") || base.Hostname() == "" || base.User != nil || base.Opaque != "" || base.RawQuery != "" || base.Fragment != "" {
			return "", fmt.Errorf("内容素材公开地址配置无效")
		}
		image, err := url.Parse(value)
		if err != nil || image == nil || (image.Scheme != "http" && image.Scheme != "https") || image.User != nil || image.Opaque != "" || image.Fragment != "" {
			return "", contentInvalid("正文图片仅支持当前用户的云空间素材，请替换外部图片")
		}
		prefix := strings.TrimSuffix(base.Path, "/") + fmt.Sprintf("/cloud/%d/", l.UserId)
		if image.Scheme != base.Scheme || !strings.EqualFold(image.Host, base.Host) || !strings.HasPrefix(image.Path, prefix) {
			if oss.Client == nil {
				return "", fmt.Errorf("内容素材存储未初始化")
			}
			const marker = "site-content-image-prefix"
			signed, err := s3.NewPresignClient(oss.Client).PresignGetObject(l.Ctx, &s3.GetObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(fmt.Sprintf("cloud/%d/%s", l.UserId, marker))})
			if err != nil {
				return "", fmt.Errorf("解析内容素材存储地址失败: %w", err)
			}
			trusted, err := url.Parse(signed.URL)
			if err != nil || trusted == nil || trusted.Hostname() == "" || !strings.HasSuffix(trusted.Path, "/"+marker) {
				return "", fmt.Errorf("内容素材存储地址配置无效")
			}
			if image.Scheme != trusted.Scheme || !strings.EqualFold(image.Host, trusted.Host) {
				return "", contentInvalid("正文图片仅支持当前用户的云空间素材，请替换外部图片")
			}
			prefix = strings.TrimSuffix(trusted.Path, marker)
		}
		if !strings.HasPrefix(image.Path, prefix) || path.Clean(image.Path) != image.Path {
			return "", contentInvalid("正文图片不属于当前用户云空间，请重新选择图片")
		}
		key = strings.TrimPrefix(image.Path, prefix)
	}
	key = strings.TrimPrefix(key, fmt.Sprintf("cloud/%d/", l.UserId))
	if key == "" || strings.HasPrefix(key, "cloud/") || strings.ContainsAny(key, "\\?#") || strings.HasPrefix(key, "/") || path.Clean(key) != key || key == "." || key == ".." || strings.HasPrefix(key, "../") {
		return "", contentInvalid("正文图片路径无效或不属于当前用户")
	}
	for _, character := range key {
		if character < 32 || character == 127 {
			return "", contentInvalid("正文图片路径无效")
		}
	}
	return key, nil
}
