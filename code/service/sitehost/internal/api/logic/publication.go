package logic

import (
	"context"
	"fmt"
	"strconv"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/internal/svc"
	"sourcebuild.cn/code/microservices/sitehost/models"
)

type SiteLogic struct {
	PG  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

// Publication 查询已发布版本
func (l *SiteLogic) Publication(req types.PublicationRequest) (types.Publication, error) {
	var result types.Publication
	projectID := req.ProjectID
	stationTable := strconv.Quote(models.SiteCityStation{}.TableName())
	projectTable := strconv.Quote(models.SiteProject{}.TableName())
	if !req.IsCity {
		var station struct {
			RootProjectID uint   `gorm:"column:root_project_id"`
			CitySlug      string `gorm:"column:city_slug"`
		}
		err := fit.HandleGormQueryError(l.PG.Raw(fmt.Sprintf(`
SELECT c.root_project_id, c.city_slug
FROM %s AS c
JOIN %s AS root ON root.id = c.root_project_id AND root.deleted_at IS NULL
JOIN %s AS child ON child.id = c.station_project_id AND child.deleted_at IS NULL
WHERE c.station_project_id = ? AND c.deleted_at IS NULL
  AND c.tenant_id = root.tenant_id AND c.creator_user_id = root.creator_user_id
  AND c.tenant_id = child.tenant_id AND c.creator_user_id = child.creator_user_id`, stationTable, projectTable, projectTable), projectID).Scan(&station).Error)
		if err != nil {
			return result, types.Unavailable(err)
		}
		if station.RootProjectID > 0 {
			result.RootID, result.CitySlug = station.RootProjectID, station.CitySlug
			return result, nil
		}
	} else {
		var station struct {
			ProjectID uint `gorm:"column:project_id"`
		}
		err := fit.HandleGormQueryError(l.PG.Raw(fmt.Sprintf(`
SELECT c.station_project_id AS project_id
FROM %s AS c
JOIN %s AS root ON root.id = c.root_project_id AND root.deleted_at IS NULL
JOIN %s AS child ON child.id = c.station_project_id AND child.deleted_at IS NULL
WHERE c.root_project_id = ? AND c.city_slug = ? AND c.deleted_at IS NULL
  AND c.tenant_id = root.tenant_id AND c.creator_user_id = root.creator_user_id
  AND c.tenant_id = child.tenant_id AND c.creator_user_id = child.creator_user_id`, stationTable, projectTable, projectTable), req.RootID, req.CitySlug).Scan(&station).Error)
		if err != nil {
			return result, types.Unavailable(err)
		}
		if station.ProjectID == 0 {
			return result, types.NotFound()
		}
		projectID = station.ProjectID
	}
	query := fmt.Sprintf(`
SELECT p.id AS project_id, p.creator_user_id, p.tenant_id, b.id AS build_id, b.artifact_prefix,
       rev.id AS revision_id, rev.dynamic_data, rev.site_spec, rev.site_settings
FROM %s AS p
JOIN %s AS rev ON rev.id = p.published_revision_id
  AND rev.project_id = p.id AND rev.tenant_id = p.tenant_id AND rev.creator_user_id = p.creator_user_id
  AND rev.deleted_at IS NULL
JOIN %s AS b ON b.id = rev.build_id
  AND b.project_id = p.id AND b.tenant_id = p.tenant_id AND b.creator_user_id = p.creator_user_id
  AND b.status = 'completed' AND b.billing_status IN ('free', 'consumed') AND b.deleted_at IS NULL
WHERE p.id = ? AND p.published_revision_id IS NOT NULL AND p.deleted_at IS NULL`, projectTable, strconv.Quote(models.SiteRevision{}.TableName()), strconv.Quote(models.SiteBuild{}.TableName()))
	if err := fit.HandleGormQueryError(l.PG.Raw(query, projectID).Scan(&result.Build).Error); err != nil {
		return result, types.Unavailable(err)
	}
	if result.Build.ProjectID == 0 {
		return result, types.NotFound()
	}
	return result, nil
}
