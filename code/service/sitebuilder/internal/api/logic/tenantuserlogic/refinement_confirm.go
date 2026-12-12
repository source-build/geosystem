package tenantuserlogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/refinement"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var errRefinementStale = errors.New("站点版本已更新，请重新创建优化会话")

// ConfirmRefinementSession 将候选页面确认为新的站点版本
func (l *SiteLogic) ConfirmRefinementSession(id uint) (any, error) {
	var session models.SiteRefinementSession
	var build models.SiteBuild
	var base models.SiteRevision
	var pages []models.SiteRefinementPage
	var assets []models.SiteArtifact
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&session))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if session.Status == "confirmed" {
			return nil
		}
		if session.Status != "active" && session.Status != "confirming" {
			return fmt.Errorf("优化会话尚不能确认")
		}
		var project models.SiteProject
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, current_revision_id, knowledge_base_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", session.ProjectID, l.TenantId, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || project.CurrentRevisionID == nil || *project.CurrentRevisionID != session.BaseRevisionID {
			return errRefinementStale
		}
		var pending int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementTurn{}).Where("session_id = ? AND status IN ?", id, []string{"queued", "running"}).Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return fmt.Errorf("优化指令尚未完成")
		}
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", id, "settled").Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return fmt.Errorf("算力账务尚未结清")
		}
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("id = ? AND project_id = ? AND tenant_id = ?", session.BaseRevisionID, session.ProjectID, l.TenantId).Take(&base))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || base.BuildID != session.BaseBuildID {
			return fmt.Errorf("基线版本无效")
		}
		if queryErr = fit.HandleGormQueryError(tx.Where("session_id = ?", id).Order("id ASC").Find(&pages).Error); queryErr != nil {
			return queryErr
		}
		if len(pages) == 0 {
			return fmt.Errorf("候选页面为空")
		}
		if queryErr = fit.HandleGormQueryError(tx.Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type = ?", session.BaseBuildID, session.ProjectID, l.TenantId, "asset").Find(&assets).Error); queryErr != nil {
			return queryErr
		}
		if session.ConfirmedBuildID != nil {
			result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("id = ? AND project_id = ? AND tenant_id = ?", *session.ConfirmedBuildID, session.ProjectID, l.TenantId).Take(&build))
			if queryErr != nil {
				return queryErr
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("待确认构建不存在")
			}
			return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "confirming").Updates(map[string]any{"status": "confirming_running", "error_message": ""}).Error)
		}
		if queryErr = billing.EnsureSiteBuildStorage(l.Ctx, l.TenantId, l.UserId); queryErr != nil {
			return queryErr
		}
		build = models.SiteBuild{ProjectID: session.ProjectID, TenantID: l.TenantId, CreatorUserID: l.UserId, KnowledgeBaseID: project.KnowledgeBaseID, Status: bizstatus.SiteBuildStoringArtifact, BillingStatus: "free", InputSnapshot: "{}", KnowledgeSnapshot: "{}", SitePlan: "{}", AIMetadata: "{}", IdempotencyKey: fmt.Sprintf("site-refinement:%d", id)}
		if queryErr = tx.Create(&build).Error; queryErr != nil {
			return queryErr
		}
		if queryErr = tx.Model(&models.SiteRefinementSession{}).Where("id = ?", id).Updates(map[string]any{"status": "confirming_running", "confirmed_build_id": build.ID, "error_message": ""}).Error; queryErr != nil {
			return queryErr
		}
		return tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: bizstatus.SiteBuildStoringArtifact, Message: "保存站点优化版本"}).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		if errors.Is(err, errRefinementStale) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if session.Status == "confirmed" {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "已确认", Result: fit.H{"build_id": session.ConfirmedBuildID, "revision_id": session.ConfirmedRevisionID}}, nil
	}
	ctx, cancel := context.WithTimeout(l.Ctx, 2*time.Minute)
	defer cancel()
	if err := refinement.ValidateCandidates(ctx, l.PG, session); err != nil {
		_ = l.PG.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "confirming_running").Updates(map[string]any{"status": "confirming", "error_message": err.Error()}).Error
		return fres.ClientErrResp(fres.StatusClientErr, "候选页面或脚本校验失败，暂不能确认")
	}
	artifacts, err := l.storeRefinementArtifacts(ctx, session, build.ID, pages, assets)
	if err != nil {
		_ = l.PG.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "confirming_running").Updates(map[string]any{"status": "confirming", "error_message": err.Error()}).Error
		return fres.InternalErrResp(fres.StatusInternalErr, "保存优化产物失败，请重试确认")
	}
	var revision models.SiteRevision
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		var locked models.SiteRefinementSession
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&locked))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if locked.Status == "confirmed" {
			if locked.ConfirmedRevisionID != nil {
				return tx.Where("id = ?", *locked.ConfirmedRevisionID).Take(&revision).Error
			}
			return fmt.Errorf("已确认版本缺失")
		}
		if locked.Status != "confirming_running" || locked.ConfirmedBuildID == nil || *locked.ConfirmedBuildID != build.ID {
			return fmt.Errorf("确认状态已变更")
		}
		var project models.SiteProject
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", session.ProjectID, l.TenantId, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || project.CurrentRevisionID == nil || *project.CurrentRevisionID != session.BaseRevisionID {
			return errRefinementStale
		}
		var pending int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", id, "settled").Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return fmt.Errorf("算力账务尚未结清")
		}
		for _, artifact := range artifacts {
			if queryErr = tx.Where("build_id = ? AND storage_key = ?", build.ID, artifact.StorageKey).FirstOrCreate(&models.SiteArtifact{}, artifact).Error; queryErr != nil {
				return queryErr
			}
		}
		var latest models.SiteRevision
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("project_id = ? AND tenant_id = ?", session.ProjectID, l.TenantId).Order("version DESC").Take(&latest))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("版本记录缺失")
		}
		revision = models.SiteRevision{ProjectID: session.ProjectID, BuildID: build.ID, TenantID: l.TenantId, CreatorUserID: l.UserId, Version: latest.Version + 1, SourceType: "ai_refinement", SiteSpec: base.SiteSpec, DynamicData: base.DynamicData, SiteSettings: base.SiteSettings, SourceRefs: base.SourceRefs, ChangeSummary: fmt.Sprintf("AI 站点优化会话 #%d；页面以该版本构建产物为准", id)}
		if queryErr = tx.Create(&revision).Error; queryErr != nil {
			return queryErr
		}
		if queryErr = tx.Model(&models.SiteBuild{}).Where("id = ?", build.ID).Update("status", bizstatus.SiteBuildCompleted).Error; queryErr != nil {
			return queryErr
		}
		if queryErr = tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: bizstatus.SiteBuildCompleted, Message: "优化版本已确认"}).Error; queryErr != nil {
			return queryErr
		}
		if queryErr = tx.Model(&models.SiteProject{}).Where("id = ?", session.ProjectID).Update("current_revision_id", revision.ID).Error; queryErr != nil {
			return queryErr
		}
		return tx.Model(&models.SiteRefinementSession{}).Where("id = ?", id).Updates(map[string]any{"status": "confirmed", "confirmed_revision_id": revision.ID, "error_message": ""}).Error
	})
	if err != nil {
		if errors.Is(err, errRefinementStale) {
			updated := l.PG.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "confirming_running").Updates(map[string]any{"status": "cleanup_pending", "error_message": err.Error()})
			if updated.Error != nil {
				return fres.InternalErrResp(fres.StatusInternalErr, "记录过期构建清理状态失败")
			}
			if updated.RowsAffected == 1 {
				if cleanupErr := refinement.CleanupStaleArtifacts(l.PG, session, build.ID, pages, assets); cleanupErr != nil {
					_ = l.PG.Model(&models.SiteRefinementSession{}).Where("id = ?", id).Update("error_message", err.Error()+"；清理临时构建失败，系统将自动重试").Error
					return fres.InternalErrResp(fres.StatusInternalErr, "过期构建清理失败，系统将自动重试")
				}
				if cleanupErr := refinement.FinishStaleCleanup(l.Ctx, l.PG, id, build.ID); cleanupErr != nil {
					return fres.InternalErrResp(fres.StatusInternalErr, "更新过期构建状态失败，系统将自动重试")
				}
			}
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		_ = l.PG.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "confirming_running").Updates(map[string]any{"status": "confirming", "error_message": "确认版本失败，请重试"}).Error
		return fres.InternalErrResp(fres.StatusInternalErr, "确认优化版本失败，请重试")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "已确认优化版本", Result: fit.H{"build_id": build.ID, "revision_id": revision.ID, "version": revision.Version}}, nil
}

func (l *SiteLogic) storeRefinementArtifacts(ctx context.Context, session models.SiteRefinementSession, buildID uint, pages []models.SiteRefinementPage, assets []models.SiteArtifact) ([]models.SiteArtifact, error) {
	bucket := viper.GetString("storage.s3.bucket")
	oldPrefix, err := refinement.BaselineObjectPrefix(ctx, l.PG, session)
	if err != nil {
		return nil, err
	}
	newPrefix := fmt.Sprintf("cloud/%d/site/%d/builds/%d/", l.UserId, session.ProjectID, buildID)
	baseURL := strings.TrimSuffix(viper.GetString("storage.s3.url"), "/")
	result := make([]models.SiteArtifact, 0, len(assets)+len(pages))
	for _, asset := range assets {
		if !strings.HasPrefix(asset.StorageKey, oldPrefix+"assets/") {
			return nil, fmt.Errorf("基线素材路径无效")
		}
		key := newPrefix + strings.TrimPrefix(asset.StorageKey, oldPrefix)
		if err := oss.CopyObject(ctx, bucket, asset.StorageKey, key); err != nil {
			return nil, err
		}
		head, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		if err != nil {
			return nil, err
		}
		if err := chargeRefinementStorage(ctx, session, buildID, key, aws.ToInt64(head.ContentLength)); err != nil {
			return nil, err
		}
		result = append(result, models.SiteArtifact{TenantID: l.TenantId, BuildID: buildID, ProjectID: session.ProjectID, ArtifactType: "asset", StorageKey: key, Checksum: asset.Checksum})
	}
	home := false
	for _, page := range pages {
		if !strings.HasPrefix(page.SourceKey, oldPrefix) || strings.Contains(page.StoragePath, "..") || page.SourceKey != oldPrefix+page.StoragePath {
			return nil, fmt.Errorf("基线页面路径无效")
		}
		html := page.CandidateHTML
		if html == "" {
			var err error
			html, err = readRefinementHTML(ctx, page.SourceKey, page.SourceChecksum)
			if err != nil {
				return nil, err
			}
		}
		if len(html) == 0 || len(html) > 2*1024*1024 {
			return nil, fmt.Errorf("页面大小无效")
		}
		html = strings.ReplaceAll(html, baseURL+"/"+oldPrefix, baseURL+"/"+newPrefix)
		key := newPrefix + page.StoragePath
		if _, err := oss.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String(key), Body: strings.NewReader(html), ContentType: aws.String("text/html; charset=utf-8"), ACL: s3types.ObjectCannedACLPublicRead}); err != nil {
			return nil, err
		}
		head, err := oss.Client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		if err != nil {
			return nil, err
		}
		if err := chargeRefinementStorage(ctx, session, buildID, key, aws.ToInt64(head.ContentLength)); err != nil {
			return nil, err
		}
		sum := sha256.Sum256([]byte(html))
		result = append(result, models.SiteArtifact{TenantID: l.TenantId, BuildID: buildID, ProjectID: session.ProjectID, ArtifactType: "html", StorageKey: key, Checksum: hex.EncodeToString(sum[:])})
		javascript := page.CandidateJS
		if !page.CandidateJSSet {
			var err error
			javascript, err = refinement.ReadSourceScript(ctx, l.PG, session, page)
			if err != nil {
				return nil, err
			}
		}
		if javascript != "" {
			scriptKey := newPrefix + sitecontent.ScriptStoragePath(page.PageID)
			if _, err := oss.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String(scriptKey), Body: strings.NewReader(javascript), ContentType: aws.String("application/javascript; charset=utf-8")}); err != nil {
				return nil, err
			}
			if err := chargeRefinementStorage(ctx, session, buildID, scriptKey, int64(len(javascript))); err != nil {
				return nil, err
			}
			scriptSum := sha256.Sum256([]byte(javascript))
			result = append(result, models.SiteArtifact{TenantID: l.TenantId, BuildID: buildID, ProjectID: session.ProjectID, ArtifactType: "script", StorageKey: scriptKey, Checksum: hex.EncodeToString(scriptSum[:])})
		}
		if page.StoragePath == "index.html" {
			home = true
		}
	}
	if !home {
		return nil, fmt.Errorf("首页产物缺失")
	}
	return result, nil
}

func chargeRefinementStorage(ctx context.Context, session models.SiteRefinementSession, buildID uint, key string, size int64) error {
	sum := sha256.Sum256([]byte(key))
	return billing.ChargeSiteBuildStorage(ctx, session.TenantID, session.CreatorUserID, buildID, key, size, fmt.Sprintf("site-build-storage:%d:%s", buildID, hex.EncodeToString(sum[:])))
}
