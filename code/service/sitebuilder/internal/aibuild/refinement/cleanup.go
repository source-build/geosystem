package refinement

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func CleanupStaleArtifacts(db *gorm.DB, session models.SiteRefinementSession, buildID uint, pages []models.SiteRefinementPage, assets []models.SiteArtifact) error {
	var count int64
	if err := fit.HandleGormQueryError(db.Model(&models.SiteRevision{}).Where("build_id = ?", buildID).Count(&count).Error); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("构建已有正式版本，不可清理")
	}
	prefix := fmt.Sprintf("cloud/%d/site/%d/builds/%d/", session.CreatorUserID, session.ProjectID, buildID)
	base, err := BaselineObjectPrefix(db.Statement.Context, db, session)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(pages)+len(assets))
	for _, asset := range assets {
		if !strings.HasPrefix(asset.StorageKey, base+"assets/") {
			return fmt.Errorf("基线素材路径无效")
		}
		keys = append(keys, prefix+strings.TrimPrefix(asset.StorageKey, base))
	}
	for _, page := range pages {
		if page.SourceKey != base+page.StoragePath || strings.Contains(page.StoragePath, "..") {
			return fmt.Errorf("基线页面路径无效")
		}
		keys = append(keys, prefix+page.StoragePath)
		if page.SourceJSKey != "" && page.SourceJSKey != base+sitecontent.ScriptStoragePath(page.PageID) {
			return fmt.Errorf("基线脚本路径无效")
		}
		keys = append(keys, prefix+sitecontent.ScriptStoragePath(page.PageID))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	for _, key := range keys {
		if err := oss.DeleteObject(ctx, viper.GetString("storage.s3.bucket"), key); err != nil {
			return err
		}
		sum := sha256.Sum256([]byte(key))
		operation := fmt.Sprintf("site-build-storage:%d:%s", buildID, hex.EncodeToString(sum[:]))
		if err := billing.ReleaseSiteBuildStorage(ctx, session.TenantID, session.CreatorUserID, operation); err != nil {
			return err
		}
	}
	return nil
}
