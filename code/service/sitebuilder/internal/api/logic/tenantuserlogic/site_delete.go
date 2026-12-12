package tenantuserlogic

import (
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizcode"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var (
	errSiteDeleteNotFound     = errors.New("站点项目不存在")
	errSiteDeleteRoot         = errors.New("总站仍有关联城市分站，请先删除城市分站")
	errSiteDeletePublished    = errors.New("站点已发布，请先取消发布")
	errSiteDeleteBuild        = errors.New("站点仍有未结束的构建或未结清的构建账务，无法删除")
	errSiteDeleteSession      = errors.New("站点仍有未结束的优化会话，无法删除")
	errSiteDeleteTurn         = errors.New("站点仍有排队或运行中的优化指令，无法删除")
	errSiteDeleteCall         = errors.New("站点仍有未结清的优化账务，无法删除")
	errSiteDeleteStateChanged = errors.New("站点状态已变化，请刷新后重试")
	errSiteDeleteContent      = errors.New("站点内容素材仍在处理或待补偿，无法删除")
)

// DeleteSiteProject 删除站点项目
func (l *SiteLogic) DeleteSiteProject(id uint) (any, error) {
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var project models.SiteProject
		projectTx, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, published_revision_id").
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if projectTx.RowsAffected == 0 {
			return errSiteDeleteNotFound
		}

		count, queryErr := sqlutil.Count(tx.Model(&models.SiteCityStation{}).Where("root_project_id = ?", id), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteRoot
		}
		if project.PublishedRevisionID != nil {
			return errSiteDeletePublished
		}

		count, queryErr = sqlutil.Count(tx.Unscoped().Model(&models.SiteBuild{}).Where("project_id = ?", id).
			Where("status NOT IN ? OR status IS NULL OR billing_status NOT IN ? OR billing_status IS NULL",
				[]bizstatus.SiteBuildStatus{bizstatus.SiteBuildCompleted, bizstatus.SiteBuildFailed, bizstatus.SiteBuildCancelled},
				[]string{billingStatusFree, "consumed", billingStatusRefunded}), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteBuild
		}

		buildIDs := tx.Unscoped().Model(&models.SiteBuild{}).Select("id").Where("project_id = ?", id)
		count, queryErr = sqlutil.Count(tx.Unscoped().Model(&models.SiteBuildObject{}).Where("build_id IN (?)", buildIDs).Where("state IN ?", []string{"pending", "cleanup_pending"}), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteContent
		}
		count, queryErr = sqlutil.Count(tx.Unscoped().Model(&models.SiteRefinementSession{}).Where("project_id = ?", id).
			Where("status NOT IN ? OR status IS NULL", []string{"active", "confirmed", "discarded", "stale"}), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteSession
		}

		sessions := tx.Unscoped().Model(&models.SiteRefinementSession{}).Select("id").Where("project_id = ?", id)
		count, queryErr = sqlutil.Count(tx.Unscoped().Model(&models.SiteRefinementTurn{}).
			Where("session_id IN (?)", sessions).Where("status IN ?", []string{"queued", "running"}), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteTurn
		}
		count, queryErr = sqlutil.Count(tx.Unscoped().Model(&models.SiteRefinementCall{}).
			Where("session_id IN (?)", sessions).Where("billing_status <> ? OR billing_status IS NULL", "settled"), 1)
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		if count > 0 {
			return errSiteDeleteCall
		}

		for _, contentModel := range []any{&models.SiteCarouselItem{}, &models.SiteArticle{}} {
			pending, err := sqlutil.Count(tx.Model(contentModel).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Where("media_state <> ? OR media_state IS NULL", "idle"))
			if err != nil {
				return err
			}
			if pending > 0 {
				return errSiteDeleteContent
			}
		}
		for _, contentModel := range []any{&models.SiteCarouselGroup{}, &models.SiteArticleCategory{}} {
			if err := fit.HandleGormQueryError(tx.Model(contentModel).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Update("archived", true).Error); err != nil {
				return err
			}
		}

		stationCount, queryErr := sqlutil.Count(tx.Model(&models.SiteCityStation{}).
			Where("station_project_id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId))
		if queryErr = fit.HandleGormQueryError(queryErr); queryErr != nil {
			return queryErr
		}
		stationTx, queryErr := fit.HandleGormQueryErrorFromTx(tx.
			Where("station_project_id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).
			Delete(&models.SiteCityStation{}))
		if queryErr != nil {
			return queryErr
		}
		if stationTx.RowsAffected != stationCount {
			return errSiteDeleteStateChanged
		}
		deleteTx, queryErr := fit.HandleGormQueryErrorFromTx(tx.
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).
			Delete(&models.SiteProject{}))
		if queryErr != nil {
			return queryErr
		}
		if deleteTx.RowsAffected != 1 {
			return errSiteDeleteStateChanged
		}
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, errSiteDeleteNotFound):
			return fres.ClientErrResp(bizcode.RecordNotFound, errSiteDeleteNotFound.Error())
		case errors.Is(err, errSiteDeleteRoot), errors.Is(err, errSiteDeletePublished),
			errors.Is(err, errSiteDeleteBuild), errors.Is(err, errSiteDeleteSession),
			errors.Is(err, errSiteDeleteTurn), errors.Is(err, errSiteDeleteCall),
			errors.Is(err, errSiteDeleteStateChanged), errors.Is(err, errSiteDeleteContent):
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		default:
			return fres.InternalErrResp(fres.StatusInternalErr, "删除失败", err)
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "删除成功"}, nil
}
