package buildstate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

const objectCleanupBatch = 50

func ReconcileObjects(ctx context.Context, db *gorm.DB) error {
	buildTable := strconv.Quote(models.SiteBuild{}.TableName())
	objectTable := strconv.Quote(models.SiteBuildObject{}.TableName())
	eligible := cleanupBuildQuery(db.WithContext(ctx).Unscoped().Model(&models.SiteBuild{}), buildTable)
	eligible = eligible.Where("NOT " + cleanupDependencySQL(buildTable+".id"))
	eligible = eligible.Select("id")
	var objects []models.SiteBuildObject
	query := db.WithContext(ctx).Unscoped().Where("build_id IN (?)", eligible).Where("state IN ?", []string{"pending", "charged", "cleanup_pending"})
	query = query.Where("NOT EXISTS (SELECT 1 FROM " + strconv.Quote(models.SiteArtifact{}.TableName()) + " artifact WHERE artifact.storage_key = " + objectTable + ".storage_key)")
	query = query.Where("NOT EXISTS (SELECT 1 FROM " + buildTable + " committed WHERE committed.artifact_prefix <> '' AND LEFT(" + objectTable + ".storage_key,LENGTH(committed.artifact_prefix)) = committed.artifact_prefix)")
	if err := fit.HandleGormQueryError(query.Order("id").Limit(objectCleanupBatch).Find(&objects).Error); err != nil {
		return err
	}
	var failures []error
	for _, object := range objects {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		build, claimed, err := claimCleanupObject(ctx, db, object)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !claimed {
			continue
		}
		err = oss.DeleteObject(ctx, viper.GetString("storage.s3.bucket"), object.StorageKey)
		if err == nil {
			err = billing.ReleaseSiteBuildStorage(ctx, build.TenantID, build.CreatorUserID, object.OperationID)
		}
		updates := map[string]any{"state": "released", "last_error": ""}
		if err != nil {
			updates = map[string]any{"state": "cleanup_pending", "last_error": cleanupError(err)}
			failures = append(failures, fmt.Errorf("回收构建对象[%d]失败: %w", object.ID, err))
		}
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		saveErr := fit.HandleGormQueryError(db.WithContext(saveCtx).Unscoped().Model(&models.SiteBuildObject{}).Where("id = ? AND state = ?", object.ID, "cleanup_pending").Updates(updates).Error)
		cancel()
		if saveErr != nil {
			failures = append(failures, saveErr)
		}
	}
	if err := trimExpiredCheckpoints(ctx, db); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

func cleanupBuildQuery(tx *gorm.DB, qualifier string) *gorm.DB {
	prefix := ""
	if qualifier != "" {
		prefix = qualifier + "."
	}
	tx = tx.Where(prefix+"execution_version = ? AND "+prefix+"status IN ?", 1, []string{"failed", "cancelled", "completed"})
	tx = tx.Where(prefix + "resume_expires_at IS NOT NULL AND " + prefix + "resume_expires_at <= CURRENT_TIMESTAMP")
	tx = tx.Where(prefix + "updated_at <= CURRENT_TIMESTAMP - INTERVAL '7 days'")
	return tx.Where("(" + prefix + "lease_expires_at IS NULL OR " + prefix + "lease_expires_at <= CURRENT_TIMESTAMP)")
}

func cleanupDependencySQL(rootID string) string {
	table := strconv.Quote(models.SiteBuild{}.TableName())
	return `EXISTS (
		WITH RECURSIVE resume_dependencies (id, status, resume_expires_at) AS (
			SELECT child.id, child.status, child.resume_expires_at
			FROM ` + table + ` child WHERE child.resume_from_build_id = ` + rootID + `
			UNION
			SELECT child.id, child.status, child.resume_expires_at
			FROM ` + table + ` child
			JOIN resume_dependencies parent ON child.resume_from_build_id = parent.id
			WHERE parent.status IN ('failed', 'cancelled')
		)
		SELECT 1 FROM resume_dependencies
		WHERE status IS NULL OR status NOT IN ('completed', 'failed', 'cancelled')
			OR (status IN ('failed', 'cancelled') AND (resume_expires_at IS NULL OR resume_expires_at > CURRENT_TIMESTAMP))
	)`
}

func lockCleanupBuild(ctx context.Context, tx *gorm.DB, buildID, projectID uint) (*models.SiteBuild, error) {
	var project models.SiteProject
	if err := fit.HandleGormQueryError(tx.WithContext(ctx).Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, tenant_id, creator_user_id").Where("id = ?", projectID).Take(&project).Error); err != nil {
		return nil, err
	}
	if project.ID == 0 {
		return nil, nil
	}
	var build models.SiteBuild
	query := tx.WithContext(ctx).Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND project_id = ?", buildID, projectID)
	query = cleanupBuildQuery(query, "")
	if err := fit.HandleGormQueryError(query.Take(&build).Error); err != nil {
		return nil, err
	}
	if build.ID == 0 || build.TenantID != project.TenantID || build.CreatorUserID != project.CreatorUserID {
		return nil, nil
	}
	var dependencies int64
	dependencyQuery := tx.Unscoped().Model(&models.SiteBuild{}).Where("id = ?", build.ID)
	dependencyQuery = dependencyQuery.Where(cleanupDependencySQL(strconv.Quote(models.SiteBuild{}.TableName()) + ".id"))
	if err := fit.HandleGormQueryError(dependencyQuery.Count(&dependencies).Error); err != nil {
		return nil, err
	}
	if dependencies != 0 {
		return nil, nil
	}
	return &build, nil
}

func cleanupObjectPrefix(build models.SiteBuild, key string) (string, error) {
	legacy, err := sitecontent.BuildObjectPrefix(build.CreatorUserID, build.ProjectID, build.ID, "")
	if err != nil {
		return "", err
	}
	runs := legacy + "runs/"
	if !strings.HasPrefix(key, runs) || strings.ContainsAny(key, "\\?#\x00\r\n") {
		return "", fmt.Errorf("拒绝回收非执行代次对象")
	}
	relative := strings.TrimPrefix(key, runs)
	parts := strings.Split(relative, "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("构建对象缺少执行代次")
	}
	prefix, err := sitecontent.BuildObjectPrefix(build.CreatorUserID, build.ProjectID, build.ID, runs+parts[0]+"/")
	if err != nil {
		return "", err
	}
	for _, part := range parts[1:] {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("构建对象相对路径无效")
		}
	}
	return prefix, nil
}

func claimCleanupObject(ctx context.Context, db *gorm.DB, object models.SiteBuildObject) (*models.SiteBuild, bool, error) {
	var owner models.SiteBuild
	if err := fit.HandleGormQueryError(db.WithContext(ctx).Unscoped().Select("id, project_id").Where("id = ?", object.BuildID).Take(&owner).Error); err != nil {
		return nil, false, err
	}
	if owner.ID == 0 {
		return nil, false, nil
	}
	var build *models.SiteBuild
	claimed := false
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		build, err = lockCleanupBuild(ctx, tx, owner.ID, owner.ProjectID)
		if err != nil || build == nil {
			return err
		}
		var current models.SiteBuildObject
		if err := fit.HandleGormQueryError(tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND build_id = ? AND state IN ?", object.ID, owner.ID, []string{"pending", "charged", "cleanup_pending"}).Take(&current).Error); err != nil {
			return err
		}
		if current.ID == 0 || current.StorageKey != object.StorageKey || current.OperationID != object.OperationID {
			return nil
		}
		prefix, err := cleanupObjectPrefix(*build, current.StorageKey)
		if err != nil {
			return nil
		}
		sum := sha256.Sum256([]byte(current.StorageKey))
		if current.OperationID != fmt.Sprintf("site-build-storage:%d:%s", build.ID, hex.EncodeToString(sum[:])) {
			return nil
		}
		if build.ArtifactPrefix != "" && strings.HasPrefix(current.StorageKey, build.ArtifactPrefix) {
			return nil
		}
		if build.Status == "completed" && build.ArtifactPrefix == "" {
			return nil
		}
		var references int64
		if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteArtifact{}).Where("LEFT(storage_key,LENGTH(?)) = ?", prefix, prefix).Count(&references).Error); err != nil {
			return err
		}
		if references != 0 {
			return nil
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteBuild{}).Where("artifact_prefix = ?", prefix).Count(&references).Error); err != nil {
			return err
		}
		if references != 0 {
			return nil
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteBuildObject{}).Where("source_key = ? AND state <> ?", current.StorageKey, "released").Count(&references).Error); err != nil {
			return err
		}
		if references != 0 {
			return nil
		}
		revisionQuery := tx.Unscoped().Model(&models.SiteRevision{}).Where("strpos(site_spec::text, ?) > 0 OR strpos(source_refs::text, ?) > 0 OR strpos(site_settings::text, ?) > 0 OR strpos(dynamic_data::text, ?) > 0", prefix, prefix, prefix, prefix)
		if build.Status != "completed" {
			revisionQuery = revisionQuery.Or("build_id = ?", build.ID)
		}
		if err := fit.HandleGormQueryError(revisionQuery.Count(&references).Error); err != nil {
			return err
		}
		if references != 0 {
			return nil
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteBuildObject{}).Where("id = ?", current.ID).Updates(map[string]any{"state": "cleanup_pending", "last_error": ""}).Error); err != nil {
			return err
		}
		claimed = true
		return nil
	})
	return build, claimed, err
}

func trimExpiredCheckpoints(ctx context.Context, db *gorm.DB) error {
	var builds []models.SiteBuild
	query := cleanupBuildQuery(db.WithContext(ctx).Unscoped(), "").Where("status IN ?", []string{"failed", "cancelled"})
	pagesTable := strconv.Quote(models.SiteBuildPage{}.TableName())
	buildTable := strconv.Quote(models.SiteBuild{}.TableName())
	query = query.Where("NOT " + cleanupDependencySQL(buildTable+".id"))
	query = query.Where("EXISTS (SELECT 1 FROM " + pagesTable + " page WHERE page.build_id = " + strconv.Quote(models.SiteBuild{}.TableName()) + ".id AND page.state <> 'expired')")
	if err := fit.HandleGormQueryError(query.Select("id, project_id").Order("id").Limit(objectCleanupBatch).Find(&builds).Error); err != nil {
		return err
	}
	remaining := objectCleanupBatch
	for _, owner := range builds {
		if remaining == 0 {
			break
		}
		err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			build, err := lockCleanupBuild(ctx, tx, owner.ID, owner.ProjectID)
			if err != nil || build == nil {
				return err
			}
			var revisions int64
			if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteRevision{}).Where("build_id = ?", build.ID).Count(&revisions).Error); err != nil {
				return err
			}
			if revisions != 0 {
				return nil
			}
			var pages []models.SiteBuildPage
			if err := fit.HandleGormQueryError(tx.Unscoped().Where("build_id = ? AND state <> ?", build.ID, "expired").Order("id").Limit(remaining).Find(&pages).Error); err != nil {
				return err
			}
			for _, page := range pages {
				var cp sitegen.Checkpoint
				if err := json.Unmarshal([]byte(page.Payload), &cp); err != nil {
					return fmt.Errorf("过期检查点[%d]损坏，保守保留", page.ID)
				}
				cp.RawResponse = ""
				cp.Candidate = nil
				cp.Plan = nil
				cp.ResponseSaved = false
				cp.State = "expired"
				cp.LastError = cleanupError(errors.New(cp.LastError))
				payload, err := json.Marshal(cp)
				if err != nil {
					return err
				}
				if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteBuildPage{}).Where("id = ?", page.ID).Updates(map[string]any{"state": "expired", "payload": string(payload)}).Error); err != nil {
					return err
				}
			}
			remaining -= len(pages)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func cleanupError(err error) string {
	if err == nil {
		return ""
	}
	text := []rune(strings.ToValidUTF8(err.Error(), "�"))
	if len(text) > 5000 {
		return string(text[:4988]) + "[错误信息已截断]"
	}
	return string(text)
}
