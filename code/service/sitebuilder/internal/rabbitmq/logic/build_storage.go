package logic

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type buildStorageError struct{ cause error }

func (e *buildStorageError) Error() string { return e.cause.Error() }
func (e *buildStorageError) Unwrap() error { return e.cause }

func isStorageError(err error) bool {
	var storageErr *buildStorageError
	return errors.As(err, &storageErr)
}

func (l *BuildLogic) storageLease(run func(*gorm.DB) error) error {
	return l.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(l.ctx, tx); err != nil {
			return err
		}
		return run(tx)
	})
}

func (l *BuildLogic) storageIntent(object *models.SiteBuildObject) error {
	return l.storageLease(func(tx *gorm.DB) error {
		var previous models.SiteBuildObject
		if err := fit.HandleGormQueryError(tx.Where("build_id = ? AND storage_key = ?", l.build.ID, object.StorageKey).Take(&previous).Error); err != nil {
			return err
		}
		if previous.ID > 0 {
			if previous.ArtifactType != object.ArtifactType || previous.SourceKey != object.SourceKey || previous.SourceETag != object.SourceETag || previous.OperationID != object.OperationID {
				return fmt.Errorf("构建对象意图不一致")
			}
			if previous.State != "pending" && previous.State != "charged" {
				return fmt.Errorf("构建对象已进入清理阶段")
			}
			if object.ArtifactType != "asset" && (previous.Checksum != object.Checksum || previous.SizeBytes != object.SizeBytes) {
				return fmt.Errorf("构建页面对象内容已变更")
			}
			*object = previous
			return nil
		}
		return fit.HandleGormQueryError(tx.Create(object).Error)
	})
}

func storageOperation(buildID uint, key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("site-build-storage:%d:%s", buildID, hex.EncodeToString(sum[:]))
}

func validStorageRelative(key string) bool {
	if key == "" || strings.ContainsAny(key, "\\?#\x00\r\n") {
		return false
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func storageAssetMetadata(key, etag string, buildID uint) map[string]string {
	keyHash := sha256.Sum256([]byte(key))
	etagHash := sha256.Sum256([]byte(etag))
	return map[string]string{"site-build-id": fmt.Sprint(buildID), "site-source-key-sha256": hex.EncodeToString(keyHash[:]), "site-source-etag-sha256": hex.EncodeToString(etagHash[:])}
}

func (l *BuildLogic) chargedAsset(buildID uint, key string) (models.SiteBuildObject, error) {
	var object models.SiteBuildObject
	err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Where("build_id = ? AND source_key = ? AND artifact_type = ? AND state = ?", buildID, key, "asset", "charged").Order("id ASC").Take(&object).Error)
	if err != nil || object.ID > 0 {
		return object, err
	}
	var pending []models.SiteBuildObject
	if err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Where("build_id = ? AND source_key = ? AND artifact_type = ? AND state = ? AND size_bytes > 0", buildID, key, "asset", "pending").Order("id DESC").Find(&pending).Error); err != nil {
		return object, err
	}
	for _, candidate := range pending {
		object = candidate
		sum := sha256.Sum256([]byte(key))
		suffix := "assets/" + hex.EncodeToString(sum[:]) + path.Ext(key)
		if !strings.HasSuffix(object.StorageKey, suffix) || object.SourceETag == "" {
			return object, fmt.Errorf("待确认素材副本路径无效")
		}
		if _, err := sitecontent.BuildObjectPrefix(l.build.CreatorUserID, l.build.ProjectID, buildID, strings.TrimSuffix(object.StorageKey, suffix)); err != nil {
			return object, err
		}
		head, err := oss.Client.HeadObject(l.ctx, &s3.HeadObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(object.StorageKey)})
		if err != nil {
			var apiErr smithy.APIError
			if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound" || apiErr.ErrorCode() == "404") {
				continue
			}
			return object, err
		}
		if aws.ToString(head.ETag) == "" || aws.ToInt64(head.ContentLength) != object.SizeBytes {
			return object, fmt.Errorf("待确认素材副本校验失败")
		}
		if object.Checksum == "" {
			for name, value := range storageAssetMetadata(key, object.SourceETag, buildID) {
				if head.Metadata[name] != value {
					return object, fmt.Errorf("待确认素材缺少可信源身份，不能替换为当前源文件")
				}
			}
			object.Checksum = aws.ToString(head.ETag)
			if buildID == l.build.ID {
				if err := l.storageLease(func(tx *gorm.DB) error {
					return fit.HandleGormQueryError(tx.Model(&models.SiteBuildObject{}).Where("id = ? AND state = ?", object.ID, "pending").Update("checksum", object.Checksum).Error)
				}); err != nil {
					return object, err
				}
			}
		} else if aws.ToString(head.ETag) != object.Checksum {
			return object, fmt.Errorf("待确认素材副本校验失败")
		}
		if buildID == l.build.ID {
			if err := l.chargeBuildObject(&object); err != nil {
				return object, err
			}
		}
		return object, nil
	}
	return models.SiteBuildObject{}, nil
}

func (l *BuildLogic) copyBuildAssets(keys []string) (map[string]string, error) {
	urls, err := l.copyFrozenAssets(keys)
	if err != nil {
		return nil, &buildStorageError{cause: err}
	}
	return urls, nil
}

func (l *BuildLogic) assetBuildLineage() ([]uint, error) {
	ids := []uint{l.build.ID}
	seen := map[uint]bool{l.build.ID: true}
	next := l.build.ResumeFromBuildID
	for next != 0 {
		if seen[next] {
			return nil, fmt.Errorf("续建来源链存在循环")
		}
		if len(ids) >= 101 {
			return nil, fmt.Errorf("续建来源链超过100跳，无法安全恢复素材")
		}
		seen[next] = true
		var source models.SiteBuild
		if err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Select("id, resume_from_build_id").Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", next, l.build.ProjectID, l.build.TenantID, l.build.CreatorUserID).Take(&source).Error); err != nil {
			return nil, err
		}
		if source.ID == 0 {
			return nil, fmt.Errorf("续建素材来源任务不存在或归属不匹配")
		}
		ids = append(ids, source.ID)
		next = source.ResumeFromBuildID
	}
	return ids, nil
}

func (l *BuildLogic) copyFrozenAssets(keys []string) (map[string]string, error) {
	prefix, err := sitecontent.BuildObjectPrefix(l.build.CreatorUserID, l.build.ProjectID, l.build.ID, l.prefix)
	if err != nil || prefix != l.prefix {
		return nil, fmt.Errorf("执行对象目录无效")
	}
	buildIDs, err := l.assetBuildLineage()
	if err != nil {
		return nil, err
	}
	var candidates int64
	if err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Model(&models.SiteBuildPage{}).Where("build_id = ? AND page_id <> ?", l.build.ID, sitegen.PlanCheckpointID).Count(&candidates).Error); err != nil {
		return nil, err
	}
	bucket := viper.GetString("storage.s3.bucket")
	base := strings.TrimSuffix(viper.GetString("storage.s3.url"), "/")
	urls := make(map[string]string, len(keys))
	l.assets = nil
	for _, key := range keys {
		if _, exists := urls[key]; exists {
			continue
		}
		if !validStorageRelative(key) {
			return nil, fmt.Errorf("素材来源路径无效")
		}
		sum := sha256.Sum256([]byte(key))
		suffix := "assets/" + hex.EncodeToString(sum[:]) + path.Ext(key)
		destination := prefix + suffix
		var frozen models.SiteBuildObject
		for _, buildID := range buildIDs {
			frozen, err = l.chargedAsset(buildID, key)
			if err != nil {
				return nil, err
			}
			if frozen.ID > 0 {
				break
			}
		}
		sourceKey := fmt.Sprintf("cloud/%d/%s", l.build.CreatorUserID, key)
		sourceETag := ""
		rootETag := ""
		if frozen.ID > 0 {
			if !strings.HasSuffix(frozen.StorageKey, suffix) || frozen.Checksum == "" || frozen.SourceETag == "" || frozen.SizeBytes <= 0 {
				return nil, fmt.Errorf("冻结素材元数据不完整")
			}
			if _, err := sitecontent.BuildObjectPrefix(l.build.CreatorUserID, l.build.ProjectID, frozen.BuildID, strings.TrimSuffix(frozen.StorageKey, suffix)); err != nil {
				return nil, err
			}
			sourceKey, sourceETag, rootETag = frozen.StorageKey, frozen.Checksum, frozen.SourceETag
		} else {
			var pending models.SiteBuildObject
			if err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Where("build_id IN ? AND source_key = ? AND artifact_type = ?", buildIDs, key, "asset").Order("id ASC").Take(&pending).Error); err != nil {
				return nil, err
			}
			if pending.ID > 0 {
				if pending.SourceETag == "" || (pending.State != "pending" && pending.State != "charged") {
					return nil, fmt.Errorf("冻结素材已失效，不能替换为当前源文件")
				}
				sourceETag, rootETag = pending.SourceETag, pending.SourceETag
			} else if candidates > 0 || len(buildIDs) > 1 {
				return nil, fmt.Errorf("续建来源链缺少冻结素材，不能重新读取当前源文件")
			}
		}
		head, err := oss.Client.HeadObject(l.ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(sourceKey)})
		if err != nil {
			return nil, fmt.Errorf("读取冻结素材失败: %w", err)
		}
		if aws.ToString(head.ETag) == "" || aws.ToInt64(head.ContentLength) <= 0 {
			return nil, fmt.Errorf("素材对象元数据无效")
		}
		if sourceETag != "" && aws.ToString(head.ETag) != sourceETag {
			return nil, fmt.Errorf("冻结素材内容已变化，不可替换已生成页面的素材")
		}
		if frozen.ID > 0 && aws.ToInt64(head.ContentLength) != frozen.SizeBytes {
			return nil, fmt.Errorf("冻结素材大小已变化")
		}
		if sourceETag == "" {
			sourceETag = aws.ToString(head.ETag)
			rootETag = sourceETag
		}
		object := models.SiteBuildObject{BuildID: l.build.ID, StorageKey: destination, SourceKey: key, SourceETag: rootETag, ArtifactType: "asset", SizeBytes: aws.ToInt64(head.ContentLength), OperationID: storageOperation(l.build.ID, destination), State: "pending"}
		if err := l.storageIntent(&object); err != nil {
			return nil, err
		}
		if object.Checksum == "" {
			if err := l.storageLease(func(tx *gorm.DB) error { return nil }); err != nil {
				return nil, err
			}
			copied, err := oss.Client.CopyObject(l.ctx, &s3.CopyObjectInput{Bucket: aws.String(bucket), Key: aws.String(destination), CopySource: aws.String(url.PathEscape(bucket + "/" + sourceKey)), CopySourceIfMatch: aws.String(sourceETag), MetadataDirective: s3types.MetadataDirectiveReplace, Metadata: storageAssetMetadata(key, rootETag, l.build.ID), ContentType: head.ContentType, ContentEncoding: head.ContentEncoding, ACL: s3types.ObjectCannedACLPublicRead})
			if err != nil {
				return nil, fmt.Errorf("复制冻结素材失败: %w", err)
			}
			if copied.CopyObjectResult == nil || aws.ToString(copied.CopyObjectResult.ETag) == "" {
				return nil, fmt.Errorf("复制素材未返回校验值")
			}
			object.Checksum = aws.ToString(copied.CopyObjectResult.ETag)
			object.SizeBytes = aws.ToInt64(head.ContentLength)
			if err := l.storageLease(func(tx *gorm.DB) error {
				return fit.HandleGormQueryError(tx.Model(&models.SiteBuildObject{}).Where("id = ? AND state = ?", object.ID, "pending").Updates(map[string]any{"checksum": object.Checksum, "size_bytes": object.SizeBytes}).Error)
			}); err != nil {
				return nil, err
			}
		}
		stored, err := oss.Client.HeadObject(l.ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(destination)})
		if err != nil {
			return nil, err
		}
		if aws.ToString(stored.ETag) != object.Checksum || aws.ToInt64(stored.ContentLength) != object.SizeBytes {
			return nil, fmt.Errorf("固化素材校验失败")
		}
		if err := l.chargeBuildObject(&object); err != nil {
			return nil, err
		}
		urls[key] = base + "/" + destination
		l.assets = append(l.assets, l.objectArtifact(object))
	}
	return urls, nil
}

func (l *BuildLogic) chargeBuildObject(object *models.SiteBuildObject) error {
	if object.State == "charged" {
		return nil
	}
	if object.State != "pending" || object.SizeBytes <= 0 || object.Checksum == "" {
		return fmt.Errorf("构建对象未完成写入")
	}
	if err := l.storageLease(func(tx *gorm.DB) error { return nil }); err != nil {
		return err
	}
	if err := billing.ChargeSiteBuildStorage(l.ctx, l.build.TenantID, l.build.CreatorUserID, l.build.ID, object.StorageKey, object.SizeBytes, object.OperationID); err != nil {
		return fmt.Errorf("构建对象容量确认失败: %w", err)
	}
	if err := l.storageLease(func(tx *gorm.DB) error {
		result := tx.Model(&models.SiteBuildObject{}).Where("id = ? AND state = ?", object.ID, "pending").Updates(map[string]any{"state": "charged", "last_error": ""})
		if err := fit.HandleGormQueryError(result.Error); err != nil {
			return err
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("构建对象容量状态已变化")
		}
		return nil
	}); err != nil {
		return err
	}
	object.State = "charged"
	return nil
}

func (l *BuildLogic) objectArtifact(object models.SiteBuildObject) models.SiteArtifact {
	return models.SiteArtifact{TenantID: l.build.TenantID, BuildID: l.build.ID, ProjectID: l.build.ProjectID, ArtifactType: object.ArtifactType, StorageKey: object.StorageKey, Checksum: object.Checksum}
}

func (l *BuildLogic) putBuildDocument(storagePath, kind, content, contentType string) (models.SiteArtifact, error) {
	if !validStorageRelative(storagePath) || content == "" {
		return models.SiteArtifact{}, fmt.Errorf("构建文档路径或内容无效")
	}
	sum := sha256.Sum256([]byte(content))
	object := models.SiteBuildObject{BuildID: l.build.ID, StorageKey: l.prefix + storagePath, ArtifactType: kind, Checksum: hex.EncodeToString(sum[:]), SizeBytes: int64(len(content)), OperationID: storageOperation(l.build.ID, l.prefix+storagePath), State: "pending"}
	if err := l.storageIntent(&object); err != nil {
		return models.SiteArtifact{}, err
	}
	if object.State != "charged" {
		if err := l.storageLease(func(tx *gorm.DB) error { return nil }); err != nil {
			return models.SiteArtifact{}, err
		}
		written, err := oss.Client.PutObject(l.ctx, &s3.PutObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(object.StorageKey), Body: strings.NewReader(content), ContentType: aws.String(contentType)})
		if err != nil {
			return models.SiteArtifact{}, err
		}
		head, err := oss.Client.HeadObject(l.ctx, &s3.HeadObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(object.StorageKey)})
		if err != nil {
			return models.SiteArtifact{}, err
		}
		if aws.ToString(written.ETag) == "" || aws.ToString(head.ETag) != aws.ToString(written.ETag) || aws.ToInt64(head.ContentLength) != object.SizeBytes {
			return models.SiteArtifact{}, fmt.Errorf("构建文档写入校验失败")
		}
		if err := l.chargeBuildObject(&object); err != nil {
			return models.SiteArtifact{}, err
		}
	}
	return l.objectArtifact(object), nil
}

func (l *BuildLogic) storeArtifact() error {
	if l.input == nil || l.project == nil || l.draft == nil || l.knowledge == nil || len(l.pages) != len(l.draft.Pages) || len(l.pages) == 0 {
		return fmt.Errorf("完整构建产物缺失")
	}
	prefix, err := sitecontent.BuildObjectPrefix(l.build.CreatorUserID, l.build.ProjectID, l.build.ID, l.prefix)
	if err != nil || prefix != l.prefix {
		return fmt.Errorf("构建交付目录无效")
	}
	expected := map[string]string{}
	for _, page := range l.draft.Pages {
		storagePath, err := render.PageStoragePath(page.Path)
		if err != nil {
			return err
		}
		if _, exists := expected[page.ID]; exists {
			return fmt.Errorf("构建页面标识重复")
		}
		expected[page.ID] = storagePath
	}
	seen := map[string]bool{}
	home := false
	artifacts := append([]models.SiteArtifact{}, l.assets...)
	for _, page := range l.pages {
		if expected[page.PageID] != page.StoragePath || seen[page.StoragePath] || page.HTML == "" || len(page.HTML) > sitegen.MaxHTMLBytes || len(page.Javascript) > sitecontent.MaxScriptBytes {
			return fmt.Errorf("构建交付页面无效")
		}
		seen[page.StoragePath] = true
		if page.StoragePath == "index.html" {
			home = true
		}
		if err := sitecontent.ValidateScript(page.Javascript, sitecontent.VisibleModuleIDs(l.input.Dynamic.ModulesForPage(page.PageID))); err != nil {
			return err
		}
		artifact, err := l.putBuildDocument(page.StoragePath, "html", page.HTML, "text/html; charset=utf-8")
		if err != nil {
			return err
		}
		artifacts = append(artifacts, artifact)
		if page.Javascript != "" {
			artifact, err := l.putBuildDocument(sitecontent.ScriptStoragePath(page.PageID), "script", page.Javascript, "application/javascript; charset=utf-8")
			if err != nil {
				return err
			}
			artifacts = append(artifacts, artifact)
		}
	}
	if !home {
		return fmt.Errorf("构建缺少首页")
	}
	settings, err := json.Marshal(l.input.Meta)
	if err != nil {
		return err
	}
	spec, err := json.Marshal(l.input.Draft)
	if err != nil {
		return err
	}
	dynamic, err := json.Marshal(l.input.Dynamic)
	if err != nil {
		return err
	}
	refs, err := json.Marshal([]fit.H{{"knowledge_base_id": l.knowledge.KnowledgeBaseID, "prompt_version": sitegen.PromptVersion}})
	if err != nil {
		return err
	}
	return l.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var project models.SiteProject
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", l.build.ProjectID, l.build.TenantID, l.build.CreatorUserID).Take(&project).Error); err != nil {
			return err
		}
		if project.ID == 0 {
			return fmt.Errorf("站点项目已删除")
		}
		if err := l.repository.LockBuild(l.ctx, tx); err != nil {
			return err
		}
		var existing models.SiteRevision
		if err := fit.HandleGormQueryError(tx.Select("id").Where("build_id = ?", l.build.ID).Take(&existing).Error); err != nil {
			return err
		}
		if existing.ID > 0 {
			return nil
		}
		for _, artifact := range artifacts {
			if !strings.HasPrefix(artifact.StorageKey, l.prefix) {
				return fmt.Errorf("交付对象不属于当前执行代次")
			}
			var object models.SiteBuildObject
			if err := fit.HandleGormQueryError(tx.Where("build_id = ? AND storage_key = ? AND state = ?", l.build.ID, artifact.StorageKey, "charged").Take(&object).Error); err != nil {
				return err
			}
			if object.ID == 0 || object.Checksum != artifact.Checksum || object.ArtifactType != artifact.ArtifactType || object.SizeBytes <= 0 {
				return fmt.Errorf("交付对象尚未完成容量确认")
			}
		}
		if err := fit.HandleGormQueryError(tx.Create(&artifacts).Error); err != nil {
			return err
		}
		var latest models.SiteRevision
		if err := fit.HandleGormQueryError(tx.Select("version").Where("project_id = ?", l.build.ProjectID).Order("version DESC").Take(&latest).Error); err != nil {
			return err
		}
		revision := models.SiteRevision{ProjectID: l.build.ProjectID, BuildID: l.build.ID, TenantID: l.build.TenantID, CreatorUserID: l.build.CreatorUserID, Version: latest.Version + 1, SourceType: "ai_build", SiteSpec: string(spec), DynamicData: string(dynamic), SiteSettings: string(settings), SourceRefs: string(refs), ChangeSummary: fmt.Sprintf("AI 构建任务 #%d", l.build.ID)}
		if err := fit.HandleGormQueryError(tx.Create(&revision).Error); err != nil {
			return err
		}
		if err := l.repository.LockBuild(l.ctx, tx); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", l.build.ID).Updates(map[string]any{"artifact_prefix": l.prefix, "status": "settling", "current_operation": "settling", "billing_attempts": 0, "lease_token": "", "lease_expires_at": nil, "next_run_at": nil}).Error)
	})
}
