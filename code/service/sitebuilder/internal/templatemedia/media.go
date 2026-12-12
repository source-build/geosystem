package templatemedia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var ErrInvalid = errors.New("模板图片无效")

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }

func PublicURL(key string) string {
	return strings.TrimSuffix(viper.GetString("storage.s3.url"), "/") + "/" + key
}

func cleanKey(key string, userID uint) (string, error) {
	key = strings.TrimPrefix(key, fmt.Sprintf("cloud/%d/", userID))
	if key == "" || key == "." || key == ".." || strings.HasPrefix(key, "cloud/") || strings.HasPrefix(key, "/") || strings.HasPrefix(key, "../") || path.Clean(key) != key || strings.ContainsAny(key, "\\?#") {
		return "", invalid("请选择当前用户云空间中的图片")
	}
	for _, c := range key {
		if c < 32 || c == 127 {
			return "", invalid("图片路径无效")
		}
	}
	return key, nil
}

func Prepare(ctx context.Context, template models.SiteTemplate, coverKey string, screenshotKeys []string) ([]models.SiteTemplateAsset, error) {
	var err error
	if template.CreatorUserID == 0 {
		return nil, invalid("模板归属无效")
	}
	if len(screenshotKeys) != 0 && (len(screenshotKeys) < 3 || len(screenshotKeys) > 5) {
		return nil, invalid("效果图可不选，选择时必须为3至5张")
	}
	base, parseErr := url.Parse(strings.TrimSuffix(viper.GetString("storage.s3.url"), "/"))
	if parseErr != nil || base == nil || (base.Scheme != "https" && base.Scheme != "http") || base.Hostname() == "" || base.User != nil || base.Opaque != "" || base.RawQuery != "" || base.Fragment != "" || oss.Client == nil {
		return nil, fmt.Errorf("模板图片存储配置无效")
	}
	workCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	keys := append([]string{coverKey}, screenshotKeys...)
	clean := make([]string, len(keys))
	unique := make([]string, 0, len(keys))
	seen := map[string]bool{}
	screenshots := map[string]bool{}
	for i, key := range keys {
		clean[i], err = cleanKey(key, template.CreatorUserID)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			if screenshots[clean[i]] {
				return nil, invalid("效果图不能重复")
			}
			screenshots[clean[i]] = true
		}
		if !seen[clean[i]] {
			unique = append(unique, clean[i])
			seen[clean[i]] = true
		}
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return nil, err
	}
	files, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(workCtx, &userpb.GetCloudFilesByKeysRequest{UserId: uint64(template.CreatorUserID), TenantId: template.TenantID, StorageKeys: unique})
	if err != nil {
		return nil, err
	}
	if files.Code != 0 {
		return nil, invalid("图片授权查询失败")
	}
	owned := map[string]bool{}
	for _, file := range files.Files {
		if seen[file.StorageKey] {
			owned[file.StorageKey] = true
		}
	}
	if len(owned) != len(unique) {
		return nil, invalid("部分图片不存在或不属于当前用户")
	}
	assets := make([]models.SiteTemplateAsset, len(clean))
	bucket := viper.GetString("storage.s3.bucket")
	for i, key := range clean {
		storageKey := fmt.Sprintf("cloud/%d/%s", template.CreatorUserID, key)
		head, headErr := oss.Client.HeadObject(workCtx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(storageKey)})
		if headErr != nil {
			return nil, headErr
		}
		size := aws.ToInt64(head.ContentLength)
		if size <= 0 || size > 20<<20 {
			return nil, invalid("每张图片必须在20MB以内")
		}
		if aws.ToString(head.ETag) == "" {
			return nil, fmt.Errorf("模板图片缺少对象校验标识")
		}
		probe, probeErr := oss.Client.GetObject(workCtx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(storageKey), Range: aws.String("bytes=0-511"), IfMatch: head.ETag})
		if probeErr != nil {
			return nil, probeErr
		}
		data, readErr := io.ReadAll(io.LimitReader(probe.Body, 512))
		_ = probe.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		mime := http.DetectContentType(data)
		if mime != "image/jpeg" && mime != "image/png" && mime != "image/gif" && mime != "image/webp" {
			return nil, invalid("只支持真实JPEG、PNG、GIF或WebP图片")
		}
		role := "screenshot"
		if i == 0 {
			role = "cover"
		}
		assets[i] = models.SiteTemplateAsset{TemplateID: template.ID, TenantID: template.TenantID, CreatorUserID: template.CreatorUserID, Role: role, Sort: i,
			StorageKey: storageKey, MimeType: mime, Size: size}
	}
	return assets, nil
}
