package tenantuserlogic

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var errPublicationProject = errors.New("publication project not found")
var errPublicationRevision = errors.New("publication revision unavailable")
var errPublicationUnsettled = errors.New("publication build unsettled")
var errPublicationHome = errors.New("publication home missing")
var errPublicationPath = errors.New("publication artifact path invalid")
var errPublicationStorage = errors.New("publication storage unavailable")

// SitePublication 查询站点发布状态
func (l *SiteLogic) SitePublication(projectID uint) (any, error) {
	var project models.SiteProject
	result, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, tenant_id, creator_user_id, published_revision_id").
		Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).First(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询发布状态失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}
	if project.PublishedRevisionID == nil {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: l.publicationResult(project, nil)}, nil
	}
	var revision models.SiteRevision
	result, err = fit.HandleGormQueryErrorFromTx(l.PG.Select("id, project_id, build_id, version").
		Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", *project.PublishedRevisionID, project.ID, l.TenantId, l.UserId).First(&revision))
	if err != nil || result.RowsAffected == 0 {
		return fres.InternalErrResp(fres.StatusInternalErr, "发布版本数据异常")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: l.publicationResult(project, &revision)}, nil
}

// PublishSiteProject 发布站点项目
func (l *SiteLogic) PublishSiteProject(projectID, revisionID uint) (any, error) {
	if revisionID == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点版本不能为空")
	}
	var revision models.SiteRevision
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var project models.SiteProject
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).First(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return errPublicationProject
		}
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", revisionID, projectID, l.TenantId, l.UserId).First(&revision))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return errPublicationRevision
		}
		var build models.SiteBuild
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Select("id, project_id, tenant_id, creator_user_id, status, billing_status, artifact_prefix").
			Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", revision.BuildID, projectID, l.TenantId, l.UserId).First(&build))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return errPublicationRevision
		}
		if build.Status != bizstatus.SiteBuildCompleted || (build.BillingStatus != "free" && build.BillingStatus != "consumed") {
			return errPublicationUnsettled
		}
		prefix, prefixErr := sitecontent.BuildObjectPrefix(build.CreatorUserID, build.ProjectID, build.ID, build.ArtifactPrefix)
		if prefixErr != nil {
			flog.Error("[site] publication artifact path invalid", zap.Uint("buildId", build.ID), zap.Error(prefixErr))
			return errPublicationPath
		}
		key := prefix + "index.html"
		var count int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteArtifact{}).
			Where("project_id = ? AND tenant_id = ? AND build_id = ? AND artifact_type = ? AND storage_key = ?", projectID, l.TenantId, build.ID, "html", key).Count(&count).Error); queryErr != nil {
			return queryErr
		}
		if count == 0 {
			return errPublicationHome
		}
		checkCtx, cancel := context.WithTimeout(l.Ctx, 8*time.Second)
		defer cancel()
		if _, queryErr = oss.Client.HeadObject(checkCtx, &s3.HeadObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(key)}); queryErr != nil {
			var apiErr smithy.APIError
			if errors.As(queryErr, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound" || apiErr.ErrorCode() == "404") {
				return errPublicationHome
			}
			flog.Warn("[site] publication home unavailable", zap.Uint("projectId", projectID), zap.Error(queryErr))
			return errPublicationStorage
		}
		if project.PublishedRevisionID != nil && *project.PublishedRevisionID == revisionID {
			return nil
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteProject{}).
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).
			Update("published_revision_id", revisionID).Error)
	})
	if err != nil {
		if errors.Is(err, errPublicationProject) {
			return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
		}
		if errors.Is(err, errPublicationRevision) {
			return fres.ClientErrResp(fres.StatusClientErr, "站点版本不存在或关联构建不可用")
		}
		if errors.Is(err, errPublicationUnsettled) {
			return fres.ClientErrResp(fres.StatusClientErr, "站点构建尚未完成或账务尚未结清")
		}
		if errors.Is(err, errPublicationHome) {
			return fres.ClientErrResp(fres.StatusClientErr, "站点版本的首页产物不存在")
		}
		if errors.Is(err, errPublicationPath) {
			return fres.InternalErrResp(fres.StatusInternalErr, "构建产物目录异常")
		}
		if errors.Is(err, errPublicationStorage) {
			return fres.InternalErrResp(fres.StatusInternalErr, "首页产物存储暂时不可用")
		}
		flog.Error("[site] publish failed", zap.Uint("projectId", projectID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "发布失败")
	}
	project := models.SiteProject{PublishedRevisionID: &revisionID}
	project.ID = projectID
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "发布成功", Result: l.publicationResult(project, &revision)}, nil
}

// UnpublishSiteProject 取消发布站点项目
func (l *SiteLogic) UnpublishSiteProject(projectID uint) (any, error) {
	var project models.SiteProject
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).First(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return errPublicationProject
		}
		if project.PublishedRevisionID == nil {
			return nil
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteProject{}).
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).
			Update("published_revision_id", nil).Error)
	})
	if err != nil {
		if errors.Is(err, errPublicationProject) {
			return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
		}
		flog.Error("[site] unpublish failed", zap.Uint("projectId", projectID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消发布失败")
	}
	project.PublishedRevisionID = nil
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "已取消发布", Result: l.publicationResult(project, nil)}, nil
}

func (l *SiteLogic) publicationResult(project models.SiteProject, revision *models.SiteRevision) fit.H {
	domain := strings.Trim(strings.TrimSpace(os.Getenv("SITE_HOST_BASE_DOMAIN")), ".")
	if domain == "" {
		domain = "sites.example.com"
	}
	url := fmt.Sprintf("https://%d.%s/", project.ID, domain)
	var station models.SiteCityStation
	query, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("root_project_id, city_slug").
		Where("station_project_id = ? AND tenant_id = ? AND creator_user_id = ?", project.ID, l.TenantId, l.UserId).Take(&station))
	if err != nil {
		flog.Error("查询城市分站发布地址失败", zap.Uint("projectId", project.ID), zap.Error(err))
	} else if query.RowsAffected > 0 {
		url = fmt.Sprintf("https://%s-%d.%s/", station.CitySlug, station.RootProjectID, domain)
	}
	result := fit.H{
		"published": false, "published_revision_id": nil, "published_build_id": nil,
		"published_version": nil, "publication_url": url,
	}
	if revision != nil {
		result["published"] = true
		result["published_revision_id"] = revision.ID
		result["published_build_id"] = revision.BuildID
		result["published_version"] = revision.Version
	}
	return result
}
