package sitetemplate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizcode"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/templatemedia"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type TemplateLogic struct {
	PG       *gorm.DB
	Ctx      context.Context
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
	Admin    bool
}

type requestError string

func (e requestError) Error() string   { return string(e) }
func clientError(message string) error { return requestError(message) }

var errMissing = errors.New("模板不存在或不可访问")

func responseError(err error) (any, error) {
	if errors.Is(err, errMissing) {
		return fres.ClientErrResp(bizcode.RecordNotFound, err.Error())
	}
	var requestErr requestError
	if errors.As(err, &requestErr) || errors.Is(err, templatemedia.ErrInvalid) {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	return fres.InternalErrResp(fres.StatusInternalErr, "模板操作失败", err)
}

func isPublic(template models.SiteTemplate) bool {
	return !template.DeletedAt.Valid && template.Status == "published" && template.ReviewStatus == "approved" && template.CoverAssetID != nil && *template.CoverAssetID > 0
}

func (l *TemplateLogic) owned(template models.SiteTemplate) bool {
	return template.TenantID == l.TenantId && template.CreatorUserID == l.UserId && template.Source == "user"
}

func (l *TemplateLogic) load(tx *gorm.DB, id uint, lock bool) (models.SiteTemplate, error) {
	var template models.SiteTemplate
	query := tx.Select("id, tenant_id, creator_user_id, source_project_id, code, name, description, source, site_type, primary_color, visual_style, snapshot, cover_asset_id, status, review_status, review_reason, version, sort, published_at, request_key, request_hash, created_at, updated_at").Where("id = ?", id)
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := fit.HandleGormQueryError(query.Take(&template).Error); err != nil {
		return template, err
	}
	if template.ID == 0 {
		return template, errMissing
	}
	return template, nil
}

func (l *TemplateLogic) sourceSnapshot(tx *gorm.DB, id uint, instructions string) (Snapshot, models.SiteProject, error) {
	var project models.SiteProject
	if id == 0 {
		return Snapshot{}, project, clientError("请选择来源项目")
	}
	if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "SHARE"}).Select("id, site_type, primary_color, visual_style, draft_data, dynamic_data").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&project).Error); err != nil {
		return Snapshot{}, project, err
	}
	if project.ID == 0 {
		return Snapshot{}, project, clientError("来源项目不存在或无权访问")
	}
	snapshot, err := makeSnapshot(project, instructions)
	return snapshot, project, err
}

func hashRequest(value any) string {
	data, _ := json.Marshal(value)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validPictures(req featurereq.SaveSiteTemplateRequest, required bool) error {
	if strings.TrimSpace(req.Name) == "" {
		return clientError("模板名称不能为空")
	}
	if len(req.ScreenshotKeys) != 0 && (len(req.ScreenshotKeys) < 3 || len(req.ScreenshotKeys) > 5) {
		return clientError("效果图可不选，选择时必须为3至5张")
	}
	if required && strings.TrimSpace(req.CoverKey) == "" {
		return clientError("请选择一张封面图")
	}
	if req.CoverKey == "" && len(req.ScreenshotKeys) > 0 {
		return clientError("更新图片时请同时选择封面和全部效果图")
	}
	seen := map[string]bool{}
	for _, key := range req.ScreenshotKeys {
		if strings.TrimSpace(key) == "" || seen[key] {
			return clientError("效果图不能为空或重复")
		}
		seen[key] = true
	}
	return nil
}

// Share 创建分享模板
func (l *TemplateLogic) Share(req featurereq.SaveSiteTemplateRequest) (any, error) {
	req.RequestKey = strings.TrimSpace(req.RequestKey)
	if req.RequestKey == "" || len(req.RequestKey) > 128 {
		return responseError(clientError("分享幂等键不能为空且最多128字节"))
	}
	if err := validPictures(req, req.Publish); err != nil {
		return responseError(err)
	}
	source := "user"
	if l.Admin {
		source = "system"
	}
	digest := hashRequest(struct {
		Source  string
		Request featurereq.SaveSiteTemplateRequest
	}{source, req})
	var assets []models.SiteTemplateAsset
	if req.CoverKey != "" {
		var err error
		assets, err = templatemedia.Prepare(l.Ctx, models.SiteTemplate{TenantID: l.TenantId, CreatorUserID: l.UserId}, req.CoverKey, req.ScreenshotKeys)
		if err != nil {
			return responseError(err)
		}
	}
	var template models.SiteTemplate
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", fmt.Sprintf("site-template-share:%s:%d:%s", l.TenantId, l.UserId, req.RequestKey)).Error); err != nil {
			return err
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Select("id, request_hash, deleted_at").Where("tenant_id = ? AND creator_user_id = ? AND request_key = ?", l.TenantId, l.UserId, req.RequestKey).Take(&template).Error); err != nil {
			return err
		}
		if template.ID != 0 {
			if template.RequestHash != digest {
				return clientError("幂等键已用于其他分享请求")
			}
			if template.DeletedAt.Valid {
				return clientError("该请求创建的模板已删除，请使用新的请求键")
			}
			var err error
			template, err = l.load(tx, template.ID, true)
			return err
		}
		snapshot, project, err := l.sourceSnapshot(tx, req.ProjectID, req.Instructions)
		if err != nil {
			return err
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			return err
		}
		template = models.SiteTemplate{TenantID: l.TenantId, CreatorUserID: l.UserId, SourceProjectID: project.ID, Code: "tpl-" + uuid.NewString(), Name: strings.TrimSpace(req.Name), Description: strings.TrimSpace(req.Description), Source: source, SiteType: project.SiteType, PrimaryColor: snapshot.Theme.PrimaryColor, VisualStyle: snapshot.Theme.Style, Snapshot: string(data), Status: "draft", ReviewStatus: "approved", Version: 1, RequestKey: req.RequestKey, RequestHash: digest}
		if err := fit.HandleGormQueryError(tx.Create(&template).Error); err != nil {
			return err
		}
		updates := map[string]any{}
		if len(assets) > 0 {
			coverID, err := l.replaceAssets(tx, template.ID, assets)
			if err != nil {
				return err
			}
			updates["cover_asset_id"] = coverID
		}
		if req.Publish {
			updates["status"], updates["published_at"] = "published", time.Now()
		}
		if len(updates) == 0 {
			return nil
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteTemplate{}).Where("id = ?", template.ID).Updates(updates).Error)
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "保存成功", Result: fit.H{"id": template.ID}}, nil
}

// Edit 编辑模板
func (l *TemplateLogic) Edit(id uint, req featurereq.SaveSiteTemplateRequest) (any, error) {
	if err := validPictures(req, false); err != nil {
		return responseError(err)
	}
	var template models.SiteTemplate
	var snapshot Snapshot
	var snapshotRaw string
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var err error
		template, err = l.load(tx, id, true)
		if err != nil {
			return err
		}
		if !l.owned(template) && !(l.Admin && template.Source == "system") {
			return errMissing
		}
		if template.Version != req.Version {
			return clientError("模板已被修改，请刷新后重试")
		}
		snapshot, err = decodeSnapshot(template.Snapshot)
		if err != nil {
			return err
		}
		if req.ProjectID > 0 && req.ProjectID != template.SourceProjectID {
			var project models.SiteProject
			snapshot, project, err = l.sourceSnapshot(tx, req.ProjectID, req.Instructions)
			if err != nil {
				return err
			}
			template.SourceProjectID, template.SiteType = project.ID, project.SiteType
			template.PrimaryColor, template.VisualStyle = snapshot.Theme.PrimaryColor, snapshot.Theme.Style
		}
		snapshot.Instructions = strings.TrimSpace(req.Instructions)
		for i := range snapshot.Draft.Pages {
			snapshot.Draft.Pages[i].Prompt = ""
		}
		snapshot.Draft.Pages[0].Prompt = snapshot.Instructions
		data, err := json.Marshal(snapshot)
		snapshotRaw = string(data)
		return err
	})
	if err != nil {
		return responseError(err)
	}
	return l.savePrepared(template, req, snapshotRaw, template.SiteType, template.PrimaryColor, template.VisualStyle, template.SourceProjectID)
}

func (l *TemplateLogic) savePrepared(template models.SiteTemplate, req featurereq.SaveSiteTemplateRequest, snapshotRaw, siteType, primaryColor, visualStyle string, sourceProjectID uint) (any, error) {
	coverID := uint(0)
	if template.CoverAssetID != nil {
		coverID = *template.CoverAssetID
	}
	var assets []models.SiteTemplateAsset
	if req.CoverKey != "" {
		var err error
		mediaOwner := template
		if l.Admin && template.Source == "system" {
			mediaOwner.TenantID, mediaOwner.CreatorUserID = l.TenantId, l.UserId
		}
		assets, err = templatemedia.Prepare(l.Ctx, mediaOwner, req.CoverKey, req.ScreenshotKeys)
		if err != nil {
			return responseError(err)
		}
	}
	status := "draft"
	if req.Publish {
		status = "published"
	} else if template.Status == "offline" {
		status = "offline"
	}
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		current, err := l.load(tx, template.ID, true)
		if err != nil {
			return err
		}
		if current.Version != template.Version {
			return clientError("模板已被修改，请刷新后重试")
		}
		if len(assets) > 0 {
			coverID, err = l.replaceAssets(tx, current.ID, assets)
			if err != nil {
				return err
			}
		}
		if status == "published" && coverID == 0 {
			return clientError("发布模板必须选择一张封面")
		}
		if coverID > 0 {
			if err := l.verifyAssets(tx, current.ID, coverID); err != nil {
				return err
			}
		}
		updates := map[string]any{"name": strings.TrimSpace(req.Name), "description": strings.TrimSpace(req.Description), "snapshot": snapshotRaw, "site_type": siteType, "primary_color": primaryColor, "visual_style": visualStyle, "source_project_id": sourceProjectID, "status": status, "review_status": "approved", "review_reason": "", "version": current.Version + 1}
		if coverID > 0 {
			updates["cover_asset_id"] = coverID
		}
		if status == "published" {
			updates["published_at"] = time.Now()
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteTemplate{}).Where("id = ? AND version = ?", current.ID, current.Version).Updates(updates).Error)
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "保存成功", Result: fit.H{"id": template.ID}}, nil
}

func (l *TemplateLogic) replaceAssets(tx *gorm.DB, templateID uint, assets []models.SiteTemplateAsset) (uint, error) {
	if err := fit.HandleGormQueryError(tx.Unscoped().Where("template_id = ?", templateID).Delete(&models.SiteTemplateAsset{}).Error); err != nil {
		return 0, err
	}
	for i := range assets {
		assets[i].TemplateID = templateID
	}
	if err := fit.HandleGormQueryError(tx.Create(&assets).Error); err != nil {
		return 0, err
	}
	return assets[0].ID, nil
}

func (l *TemplateLogic) verifyAssets(tx *gorm.DB, id, coverID uint) error {
	var assets []models.SiteTemplateAsset
	if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, role").Where("template_id = ?", id).Find(&assets).Error); err != nil {
		return err
	}
	screenshots, hasCover := 0, false
	for _, asset := range assets {
		if asset.Role == "cover" && asset.ID == coverID {
			hasCover = true
		} else if asset.Role == "screenshot" {
			screenshots++
		}
	}
	if !hasCover || (screenshots != 0 && (screenshots < 3 || screenshots > 5)) {
		return clientError("模板封面或效果图数量无效")
	}
	return nil
}

// Status 切换模板上下架
func (l *TemplateLogic) Status(id uint, req featurereq.SiteTemplateStatusRequest) (any, error) {
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		template, err := l.load(tx, id, true)
		if err != nil {
			return err
		}
		if !l.Admin && !l.owned(template) {
			return errMissing
		}
		if l.Admin && template.Source == "user" && req.Status != "offline" {
			return clientError("管理员只能下架用户分享")
		}
		if template.Version != req.Version {
			return clientError("模板已被修改，请刷新后重试")
		}
		updates := map[string]any{"status": req.Status, "version": template.Version + 1}
		if req.Status == "published" {
			if template.CoverAssetID == nil || *template.CoverAssetID == 0 {
				return clientError("请选择模板封面")
			}
			if err := l.verifyAssets(tx, id, *template.CoverAssetID); err != nil {
				return err
			}
			updates["review_status"], updates["review_reason"], updates["published_at"] = "approved", "", time.Now()
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteTemplate{}).Where("id = ?", id).Updates(updates).Error)
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "操作成功"}, nil
}

// Delete 删除模板
func (l *TemplateLogic) Delete(id uint) (any, error) {
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		template, err := l.load(tx, id, true)
		if err != nil {
			return err
		}
		if !l.Admin && !l.owned(template) {
			return errMissing
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteTemplate{}).Where("id = ?", id).Updates(map[string]any{"status": "offline", "version": template.Version + 1, "cover_asset_id": nil}).Error); err != nil {
			return err
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Where("template_id = ?", id).Delete(&models.SiteTemplateAsset{}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Delete(&models.SiteTemplate{}, id).Error)
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "删除成功"}, nil
}

// React 设置模板互动
func (l *TemplateLogic) React(id uint, kind string, enabled bool) (any, error) {
	if kind != "like" && kind != "favorite" {
		return responseError(clientError("不支持的互动类型"))
	}
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if enabled {
			template, err := l.load(tx, id, true)
			if err != nil {
				return err
			}
			if !isPublic(template) {
				return errMissing
			}
			reaction := models.SiteTemplateReaction{TemplateID: id, UserID: l.UserId, TenantID: l.TenantId, Kind: kind}
			return fit.HandleGormQueryError(tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "template_id"}, {Name: "user_id"}, {Name: "kind"}}, DoNothing: true}).Create(&reaction).Error)
		}
		return fit.HandleGormQueryError(tx.Unscoped().Where("template_id = ? AND user_id = ? AND kind = ?", id, l.UserId, kind).Delete(&models.SiteTemplateReaction{}).Error)
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "操作成功"}, nil
}
