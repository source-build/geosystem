package tenantuserlogic

import (
	"fmt"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

// InsertSiteProject 创建项目并校验动态内容
func (l *SiteLogic) InsertSiteProject(tx *gorm.DB, project *models.SiteProject, dynamicRaw string) error {
	if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", fmt.Sprintf("site-project-slug:%s:%s", l.TenantId, project.Slug)).Error); err != nil {
		return err
	}
	count, err := sqlutil.Count(tx.Model(&models.SiteProject{}).Where("tenant_id = ? AND slug = ?", l.TenantId, project.Slug), 1)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("站点标识已存在")
	}
	project.DynamicData = sitecontent.EmptyDynamicData
	if project.TemplateDynamicData == "" {
		project.TemplateDynamicData = sitecontent.EmptyDynamicData
	}
	if err := fit.HandleGormQueryError(tx.Create(project).Error); err != nil {
		return err
	}
	if dynamicRaw == "" {
		dynamicRaw = sitecontent.EmptyDynamicData
	}
	dynamicRaw, err = l.validateSiteDynamic(tx, project.ID, project.DraftData, dynamicRaw)
	if err != nil {
		return err
	}
	project.DynamicData = dynamicRaw
	return fit.HandleGormQueryError(tx.Model(&models.SiteProject{}).Where("id = ?", project.ID).Update("dynamic_data", dynamicRaw).Error)
}
