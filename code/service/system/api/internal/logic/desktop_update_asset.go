package logic

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

const maxDesktopInstallerSize = 350 << 20
const maxDesktopBlockmapSize = 8 << 20
const maxDesktopManifestSize = 64 << 10
const desktopAssetPrefix = "desktop-updates"

var desktopInstallerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,200}\.exe$`)

type desktopManifest struct {
	Version string                `yaml:"version"`
	Files   []desktopManifestFile `yaml:"files"`
	Path    string                `yaml:"path"`
	SHA512  string                `yaml:"sha512"`
}

type desktopManifestFile struct {
	URL    string `yaml:"url"`
	SHA512 string `yaml:"sha512"`
	Size   int64  `yaml:"size"`
}

type desktopUploadLink struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

type desktopUpload struct {
	ID        string            `json:"id"`
	Installer desktopUploadLink `json:"installer"`
	Blockmap  desktopUploadLink `json:"blockmap"`
	Manifest  desktopUploadLink `json:"manifest"`
}

func DesktopManifest(release models.DesktopUpdateRelease) ([]byte, error) {
	return yaml.Marshal(desktopManifest{
		Version: release.Version, Path: release.Installer, SHA512: release.SHA512,
		Files: []desktopManifestFile{{URL: release.Installer, SHA512: release.SHA512, Size: release.InstallerSize}},
	})
}

// PrepareUpload 仅签发地址，文件由浏览器直接传入对象存储。
func (l DesktopUpdateLogic) PrepareUpload(ctx context.Context, req types.DesktopUploadRequest) (desktopUpload, error) {
	var upload desktopUpload
	if req.InstallerSize <= 0 || req.InstallerSize > maxDesktopInstallerSize ||
		req.BlockmapSize <= 0 || req.BlockmapSize > maxDesktopBlockmapSize ||
		req.ManifestSize <= 0 || req.ManifestSize > maxDesktopManifestSize {
		return upload, fmt.Errorf("%w：发布文件大小超出限制", ErrDesktopRequest)
	}
	if err := l.ValidateReleaseTargets(req.DesktopReleaseTargets); err != nil {
		return upload, err
	}
	bucket, err := desktopBucket()
	if err != nil {
		return upload, err
	}
	return buildDesktopUploadLinks(ctx, oss.Client, bucket)
}

func buildDesktopUploadLinks(ctx context.Context, storage *s3.Client, bucket string) (desktopUpload, error) {
	upload := desktopUpload{ID: uuidutil.GenerateShort22()}
	client := s3.NewPresignClient(storage, func(options *s3.PresignOptions) {
		options.ClientOptions = append(options.ClientOptions, func(client *s3.Options) {
			client.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		})
	})
	for _, item := range []struct {
		ext  string
		link *desktopUploadLink
	}{
		{".exe", &upload.Installer},
		{".exe.blockmap", &upload.Blockmap},
		{".yml", &upload.Manifest},
	} {
		presigned, err := client.PresignPutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(bucket), Key: aws.String(path.Join(desktopAssetPrefix, "uploads", upload.ID+item.ext)),
			ACL: s3types.ObjectCannedACLPublicRead, ContentType: aws.String("application/octet-stream"),
		}, func(options *s3.PresignOptions) { options.Expires = 15 * time.Minute })
		if err != nil {
			return desktopUpload{}, err
		}
		*item.link = desktopUploadLink{
			URL:     presigned.URL,
			Headers: map[string]string{"content-type": "application/octet-stream", "x-amz-acl": "public-read"},
		}
		for name := range presigned.SignedHeader {
			if !strings.EqualFold(name, "Host") {
				item.link.Headers[strings.ToLower(name)] = presigned.SignedHeader.Get(name)
			}
		}
	}
	return upload, nil
}

// Publish 校验直传文件并在 S3 内复制成独立的发布对象，直传链接无法覆盖已发布文件。
func (l DesktopUpdateLogic) Publish(ctx context.Context, req types.DesktopReleaseRequest, files *FileManageLogic, userID uint) (models.DesktopUpdateRelease, error) {
	var release models.DesktopUpdateRelease
	rawID, err := base64.RawURLEncoding.Strict().DecodeString(req.UploadID)
	if err != nil || len(rawID) != 16 || req.EffectiveAt.IsZero() {
		return release, ErrDesktopRequest
	}
	if err := l.ValidateReleaseTargets(req.DesktopReleaseTargets); err != nil {
		return release, err
	}
	bucket, err := desktopBucket()
	if err != nil {
		return release, err
	}

	sourceKey := path.Join(desktopAssetPrefix, "uploads", req.UploadID)
	metadata, err := readUploadedDesktopManifest(ctx, bucket, sourceKey+".yml")
	if err != nil {
		return release, err
	}

	installer, err := oss.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(sourceKey + ".exe")})
	if err != nil {
		return release, desktopUploadError(err)
	}
	digestErr := verifyDesktopInstaller(installer.Body, aws.ToInt64(installer.ContentLength), metadata.Files[0])
	installer.Body.Close()
	if digestErr != nil {
		return release, digestErr
	}
	blockmap, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(sourceKey + ".exe.blockmap")})
	if err != nil {
		return release, desktopUploadError(err)
	}
	if size := aws.ToInt64(blockmap.ContentLength); size <= 0 || size > maxDesktopBlockmapSize ||
		aws.ToString(blockmap.ETag) == "" || aws.ToString(installer.ETag) == "" {
		return release, fmt.Errorf("%w：差分文件无效或上传未完成", ErrDesktopRequest)
	}

	releaseID, err := uuid.NewV7()
	if err != nil {
		return release, err
	}
	release = models.DesktopUpdateRelease{
		ID: releaseID.String(), Platform: req.Platform, Arch: req.Arch, Version: metadata.Version,
		EffectiveAt: req.EffectiveAt.UTC(), Installer: metadata.Path,
		InstallerSize: metadata.Files[0].Size, SHA512: metadata.Files[0].SHA512,
	}

	var copied []string
	var records []models.FileManageRecord
	published := false
	defer func() {
		if published {
			copied = []string{sourceKey + ".exe", sourceKey + ".exe.blockmap", sourceKey + ".yml"}
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
		defer cancel()
		for _, key := range copied {
			if err := oss.DeleteObject(cleanup, bucket, key); err != nil {
				fmt.Printf("[desktop-update] 清理 %s 失败: %v\n", key, err)
			}
		}
	}()

	for _, item := range []struct {
		name     string
		ext      string
		etag     *string
		size     int64
		mimeType string
	}{
		{release.Installer, ".exe", installer.ETag, release.InstallerSize, aws.ToString(installer.ContentType)},
		{release.Installer + ".blockmap", ".exe.blockmap", blockmap.ETag, aws.ToInt64(blockmap.ContentLength), aws.ToString(blockmap.ContentType)},
	} {
		key := desktopObjectKey(release.ID, item.name)
		copied = append(copied, key)
		result, err := oss.Client.CopyObject(ctx, &s3.CopyObjectInput{
			Bucket: aws.String(bucket), Key: aws.String(key), CopySource: aws.String(bucket + "/" + sourceKey + item.ext),
			CopySourceIfMatch: item.etag, ACL: s3types.ObjectCannedACLPublicRead,
		})
		if err != nil {
			return release, err
		}
		var etag string
		if result.CopyObjectResult != nil {
			etag = aws.ToString(result.CopyObjectResult.ETag)
		}
		records = append(records, newFileManageRecord(userID, bucket, key, item.name, string(s3types.ObjectCannedACLPublicRead), item.size, item.mimeType, etag))
	}
	if err := l.saveRelease(release, req.DesktopReleaseTargets); err != nil {
		return release, err
	}
	published = true

	go func() {
		recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := l.recordDesktopFiles(recordCtx, files, records); err != nil {
			fmt.Printf("[desktop-update] 发布 %s 的文件登记失败: %v\n", release.ID, err)
		}
	}()
	return release, nil
}

// recordDesktopFiles 沿用发布后的异步登记，两个对象的登记记录要么同时写入，要么都不写入。
func (l DesktopUpdateLogic) recordDesktopFiles(ctx context.Context, files *FileManageLogic, records []models.FileManageRecord) error {
	if files == nil || files.DB == nil || files.PG == nil {
		return fmt.Errorf("文件管理存储未配置")
	}
	return files.PG.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "file_manage/"+desktopAssetPrefix).Error; err != nil {
			return err
		}
		dir := models.FileDirectoryManage{ParentId: 0, Key: desktopAssetPrefix}
		if err := files.DB.WithContext(ctx).Where("parent_id = ? AND `key` = ?", dir.ParentId, dir.Key).
			Attrs(models.FileDirectoryManage{Label: "桌面端更新", IsDel: 1}).FirstOrCreate(&dir).Error; err != nil {
			return fmt.Errorf("初始化桌面端更新文件目录: %w", err)
		}
		if err := tx.Create(&records).Error; err != nil {
			return fmt.Errorf("登记桌面端更新文件: %w", err)
		}
		return nil
	})
}

func desktopBucket() (string, error) {
	bucket := viper.GetString("storage.s3.bucket")
	if bucket == "" || oss.Client == nil {
		return "", fmt.Errorf("桌面端发布存储未配置")
	}
	return bucket, nil
}

func desktopUploadError(err error) error {
	var apiError smithy.APIError
	if errors.As(err, &apiError) && (apiError.ErrorCode() == "NoSuchKey" || apiError.ErrorCode() == "NotFound") {
		return fmt.Errorf("%w：发布文件未上传完成", ErrDesktopRequest)
	}
	return err
}

func readUploadedDesktopManifest(ctx context.Context, bucket, key string) (desktopManifest, error) {
	var metadata desktopManifest
	object, err := oss.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		return metadata, desktopUploadError(err)
	}
	defer object.Body.Close()
	if size := aws.ToInt64(object.ContentLength); size <= 0 || size > maxDesktopManifestSize {
		return metadata, fmt.Errorf("%w：latest.yml 大小无效", ErrDesktopRequest)
	}
	return parseDesktopManifest(io.LimitReader(object.Body, maxDesktopManifestSize))
}

func parseDesktopManifest(source io.Reader) (desktopManifest, error) {
	var metadata desktopManifest
	err := yaml.NewDecoder(source).Decode(&metadata)
	if err != nil || !isDesktopVersion(metadata.Version) || len(metadata.Files) != 1 {
		return metadata, fmt.Errorf("%w：latest.yml 版本或文件列表无效", ErrDesktopRequest)
	}
	file := metadata.Files[0]
	if !desktopInstallerPattern.MatchString(file.URL) || file.Size <= 0 || file.Size > maxDesktopInstallerSize ||
		(metadata.Path != "" && metadata.Path != file.URL) ||
		(metadata.SHA512 != "" && metadata.SHA512 != file.SHA512) {
		return metadata, fmt.Errorf("%w：latest.yml 与安装包文件不匹配", ErrDesktopRequest)
	}
	metadata.Path = file.URL
	return metadata, nil
}

func verifyDesktopInstaller(binary io.Reader, size int64, file desktopManifestFile) error {
	if size != file.Size {
		return fmt.Errorf("%w：安装包大小与 latest.yml 不一致", ErrDesktopRequest)
	}
	magic := make([]byte, 2)
	if _, err := io.ReadFull(binary, magic); err != nil || string(magic) != "MZ" {
		return fmt.Errorf("%w：安装包不是 Windows 可执行文件", ErrDesktopRequest)
	}
	hash := sha512.New()
	_, _ = hash.Write(magic)
	if _, err := io.Copy(hash, io.LimitReader(binary, size)); err != nil {
		return err
	}
	if digest := base64.StdEncoding.EncodeToString(hash.Sum(nil)); digest != file.SHA512 {
		return fmt.Errorf("%w：安装包 SHA-512 与 latest.yml 不一致", ErrDesktopRequest)
	}
	return nil
}

func desktopObjectKey(releaseID, name string) string {
	id, err := uuid.Parse(releaseID)
	if err == nil && id.Version() == 7 {
		ext := ".exe"
		if strings.HasSuffix(name, ".blockmap") {
			ext += ".blockmap"
		}
		return path.Join(desktopAssetPrefix, base64.RawURLEncoding.EncodeToString(id[:])+ext)
	}
	return path.Join(desktopAssetPrefix, releaseID, name)
}

func DesktopAsset(ctx context.Context, release models.DesktopUpdateRelease, asset, byteRange string) (*s3.GetObjectOutput, error) {
	bucket, err := desktopBucket()
	if err != nil {
		return nil, err
	}
	req := &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(desktopObjectKey(release.ID, asset))}
	if strings.HasPrefix(byteRange, "bytes=") {
		req.Range = aws.String(byteRange)
	}
	return oss.Client.GetObject(ctx, req)
}
