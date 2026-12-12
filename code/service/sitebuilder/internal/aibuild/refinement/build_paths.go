package refinement

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func BaselineObjectPrefix(ctx context.Context, db *gorm.DB, session models.SiteRefinementSession) (string, error) {
	var build models.SiteBuild
	if err := fit.HandleGormQueryError(db.WithContext(ctx).Select("id, artifact_prefix").Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ? AND billing_status IN ?", session.BaseBuildID, session.ProjectID, session.TenantID, session.CreatorUserID, "completed", []string{"free", "consumed"}).Take(&build).Error); err != nil {
		return "", err
	}
	if build.ID == 0 {
		return "", fmt.Errorf("优化基线构建不存在或未结算")
	}
	return sitecontent.BuildObjectPrefix(session.CreatorUserID, session.ProjectID, session.BaseBuildID, build.ArtifactPrefix)
}
