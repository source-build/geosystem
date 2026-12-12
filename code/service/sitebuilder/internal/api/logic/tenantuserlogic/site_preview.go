package tenantuserlogic

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/refinement"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (l *SiteLogic) ownedPreviewRevision(buildID uint) (models.SiteRevision, error) {
	var build models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.Select("id, project_id, status, billing_status").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", buildID, l.TenantId, l.UserId).Take(&build).Error); err != nil {
		return models.SiteRevision{}, err
	}
	if build.ID == 0 || build.Status != bizstatus.SiteBuildCompleted || (build.BillingStatus != "free" && build.BillingStatus != "consumed") {
		return models.SiteRevision{}, fmt.Errorf("构建尚未完成或不存在")
	}
	var project models.SiteProject
	if err := fit.HandleGormQueryError(l.PG.Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", build.ProjectID, l.TenantId, l.UserId).Take(&project).Error); err != nil {
		return models.SiteRevision{}, err
	}
	if project.ID == 0 {
		return models.SiteRevision{}, fmt.Errorf("站点项目不存在")
	}
	var revision models.SiteRevision
	if err := fit.HandleGormQueryError(l.PG.Where("build_id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", buildID, project.ID, l.TenantId, l.UserId).Take(&revision).Error); err != nil {
		return revision, err
	}
	if revision.ID == 0 {
		return revision, fmt.Errorf("构建版本不存在")
	}
	return revision, nil
}

func previewDocument(document, javascript string, modules []sitecontent.Module) (fit.H, error) {
	channelBytes := make([]byte, 32)
	if _, err := rand.Read(channelBytes); err != nil {
		return nil, err
	}
	channel := hex.EncodeToString(channelBytes)
	ids := sitecontent.VisibleModuleIDs(modules)
	if err := sitecontent.ValidateScript(javascript, ids); err != nil {
		return nil, err
	}
	mediaSource := "'none'"
	base, err := url.Parse(viper.GetString("storage.s3.url"))
	if err != nil {
		return nil, err
	}
	if (base.Scheme == "https" || base.Scheme == "http") && base.Host != "" && base.User == nil {
		mediaSource = base.Scheme + "://" + base.Host
	}
	html, err := sitecontent.AssemblePreview(document, channel, javascript, mediaSource, ids)
	if err != nil {
		return nil, err
	}
	return fit.H{"html": html, "channel": channel, "module_ids": ids}, nil
}

// PreviewSiteBuild 读取构建预览
func (l *SiteLogic) PreviewSiteBuild(buildID uint, pageID string) (any, error) {
	revision, err := l.ownedPreviewRevision(buildID)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	draft, err := render.ParseDraft(revision.SiteSpec)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "版本页面结构无效")
	}
	pages := []fit.H{}
	storagePath := ""
	for _, page := range draft.Pages {
		pages = append(pages, fit.H{"id": page.ID, "name": page.Name})
		if pageID == "" {
			pageID = page.ID
		}
		if page.ID == pageID {
			storagePath, err = render.PageStoragePath(page.Path)
			if err != nil {
				return fres.InternalErrResp(fres.StatusInternalErr, "版本页面路径无效")
			}
		}
	}
	if storagePath == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "页面不属于当前构建")
	}
	prefix, err := refinement.BaselineObjectPrefix(l.Ctx, l.PG, models.SiteRefinementSession{CreatorUserID: l.UserId, TenantID: l.TenantId, ProjectID: revision.ProjectID, BaseBuildID: buildID})
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "构建产物前缀无效")
	}
	var artifact models.SiteArtifact
	if err := fit.HandleGormQueryError(l.PG.Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type = ? AND storage_key = ?", buildID, revision.ProjectID, l.TenantId, "html", prefix+storagePath).Take(&artifact).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询页面产物失败")
	}
	if artifact.ID == 0 || artifact.Checksum == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "页面产物不存在")
	}
	document, err := readRefinementHTML(l.Ctx, artifact.StorageKey, artifact.Checksum)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取页面产物失败")
	}
	var script models.SiteArtifact
	if err := fit.HandleGormQueryError(l.PG.Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type = ? AND storage_key = ?", buildID, revision.ProjectID, l.TenantId, "script", prefix+sitecontent.ScriptStoragePath(pageID)).Take(&script).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询页面脚本失败")
	}
	javascript := ""
	if script.ID != 0 {
		javascript, err = readRefinementHTML(l.Ctx, script.StorageKey, script.Checksum)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "读取页面脚本失败")
		}
	}
	dynamic, err := sitecontent.ParseDynamic(revision.DynamicData)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "动态配置无效")
	}
	result, err := previewDocument(document, javascript, dynamic.ModulesForPage(pageID))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "装配页面预览失败")
	}
	result["page_id"], result["pages"], result["revision_id"] = pageID, pages, revision.ID
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: result}, nil
}

func (l *SiteLogic) refinementPreviewDocument(session models.SiteRefinementSession, page models.SiteRefinementPage, document string) (any, error) {
	prefix, prefixErr := refinement.BaselineObjectPrefix(l.Ctx, l.PG, session)
	if prefixErr != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "候选基线产物前缀无效")
	}
	if page.SourceKey != prefix+page.StoragePath || strings.Contains(page.StoragePath, "..") {
		return fres.InternalErrResp(fres.StatusInternalErr, "候选来源无效")
	}
	var revision models.SiteRevision
	if err := fit.HandleGormQueryError(l.PG.Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", session.BaseRevisionID, session.ProjectID, l.TenantId, l.UserId).Take(&revision).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询候选基线失败")
	}
	if revision.ID == 0 || revision.BuildID != session.BaseBuildID {
		return fres.ClientErrResp(fres.StatusClientErr, "基线版本不存在")
	}
	var project models.SiteProject
	if err := fit.HandleGormQueryError(l.PG.Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", session.ProjectID, l.TenantId, l.UserId).Take(&project).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询站点项目失败")
	}
	if project.ID == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}
	javascript := page.CandidateJS
	var err error
	if !page.CandidateJSSet {
		javascript, err = refinement.ReadSourceScript(l.Ctx, l.PG, session, page)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "读取候选脚本失败")
		}
	}
	dynamic, err := sitecontent.ParseDynamic(revision.DynamicData)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "基线动态配置无效")
	}
	result, err := previewDocument(document, javascript, dynamic.ModulesForPage(page.PageID))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "装配候选预览失败")
	}
	result["page_id"], result["revision_id"], result["modified"] = page.PageID, revision.ID, page.CandidateHTML != "" || page.CandidateJSSet
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: result}, nil
}

// PreviewSiteModule 读取预览模块内容
func (l *SiteLogic) PreviewSiteModule(buildID, sessionID uint, moduleID string, page int) (any, error) {
	var revision models.SiteRevision
	var err error
	if sessionID != 0 {
		session, queryErr := l.ownedRefinement(sessionID)
		if queryErr != nil || session.Status == "discarded" {
			return fres.ClientErrResp(fres.StatusClientErr, "预览会话不存在或已放弃")
		}
		if err := fit.HandleGormQueryError(l.PG.Where("id = ? AND project_id = ? AND build_id = ? AND tenant_id = ? AND creator_user_id = ?", session.BaseRevisionID, session.ProjectID, session.BaseBuildID, l.TenantId, l.UserId).Take(&revision).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询预览基线失败")
		}
	} else {
		revision, err = l.ownedPreviewRevision(buildID)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
	}
	if revision.ID == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "预览版本不存在")
	}
	dynamic, err := sitecontent.ParseDynamic(revision.DynamicData)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "预览动态配置无效")
	}
	module, ok := dynamic.FindModule(moduleID)
	if !ok {
		return fres.ClientErrResp(fres.StatusClientErr, "模块不属于预览版本")
	}
	result, err := sitecontent.QuerySiteModuleData(l.Ctx, l.PG, revision.ProjectID, l.TenantId, l.UserId, module, page)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "读取预览内容失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: result}, nil
}
