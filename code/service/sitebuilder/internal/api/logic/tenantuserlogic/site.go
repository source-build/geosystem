package tenantuserlogic

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizcode"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/cityprofile"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/producer"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type SiteLogic struct {
	PG       *gorm.DB
	Ctx      context.Context
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

const (
	billingStatusFree        = "free"
	billingStatusPreDeducted = "pre_deducted"
	billingStatusRefunding   = "refunding"
	billingStatusRefunded    = "refunded"
)

func billingStatusForAmount(amount float64) string {
	if amount <= 0 {
		return billingStatusFree
	}
	return billingStatusPreDeducted
}

// CreateSiteProject 创建站点项目
func (l *SiteLogic) CreateSiteProject(req tenantuserreq.CreateSiteProjectRequest) (any, error) {
	var count int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteProject{}).Scopes(scopes.WithTenant(l.TenantId)).Where("slug = ?", req.Slug).Count(&count).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点标识已存在")
	}

	draftData, err := marshalOrDefault(req.DraftData, "{}")
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "草稿数据格式错误")
	}
	var project models.SiteProject
	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		project = models.SiteProject{
			TenantID:          l.TenantId,
			CreatorUserID:     l.UserId,
			Name:              req.Name,
			Slug:              req.Slug,
			SiteType:          req.SiteType,
			TemplateCode:      req.TemplateCode,
			KnowledgeBaseID:   req.KnowledgeBaseID,
			LogoText:          req.LogoText,
			LogoImageKey:      req.LogoImageKey,
			FaviconKey:        req.FaviconKey,
			SeoTitle:          req.SeoTitle,
			SeoDescription:    req.SeoDescription,
			ContactButtonText: req.ContactButtonText,
			PrimaryColor:      req.PrimaryColor,
			VisualStyle:       req.VisualStyle,
			DraftData:         draftData,
		}
		dynamicRaw := sitecontent.EmptyDynamicData
		if len(req.DynamicData) > 0 {
			dynamicRaw = string(req.DynamicData)
		}
		return l.InsertSiteProject(tx, &project, dynamicRaw)
	}); err != nil {
		if errors.Is(err, errSiteDynamic) || err.Error() == "站点标识已存在" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": project.ID}}, nil
}

// SiteProjectList 查询站点项目列表
func (l *SiteLogic) SiteProjectList(req tenantuserreq.QuerySiteProjectListRequest) (any, error) {
	revisionTable := strconv.Quote(models.SiteRevision{}.TableName())
	query := l.PG.Model(&models.SiteProject{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("creator_user_id = ?", l.UserId).
		Where(fmt.Sprintf("NOT EXISTS (SELECT 1 FROM %s AS station WHERE station.station_project_id = %s.id AND station.deleted_at IS NULL)", strconv.Quote(models.SiteCityStation{}.TableName()), strconv.Quote(models.SiteProject{}.TableName())))
	if req.Name != "" {
		query = query.Where("name ILIKE ?", "%"+req.Name+"%")
	}

	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		flog.Error("SiteProjectList failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Select(fmt.Sprintf("id, name, slug, site_type, template_code, source_template_id, template_name, template_source, primary_color, visual_style, knowledge_base_id, current_revision_id, published_revision_id, draft_data, (SELECT version FROM %s WHERE id = current_revision_id) AS version, (SELECT version FROM %s WHERE id = published_revision_id) AS published_version, created_at, updated_at", revisionTable, revisionTable)).Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("SiteProjectList failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	stationCounts := make(map[string]map[string]any, len(rows))
	if len(rows) > 0 {
		rootIDs := make([]any, 0, len(rows))
		for _, row := range rows {
			rootIDs = append(rootIDs, row["id"])
		}
		stationTable := strconv.Quote(models.SiteCityStation{}.TableName())
		var counts []map[string]any
		stationQuery := l.PG.Model(&models.SiteCityStation{}).
			Select(fmt.Sprintf("%s.root_project_id::text AS root_project_id, COUNT(*) AS city_station_count, COUNT(*) FILTER (WHERE p.published_revision_id IS NOT NULL) AS published_city_station_count", stationTable)).
			Joins(fmt.Sprintf("JOIN %s AS p ON p.id = %s.station_project_id AND p.deleted_at IS NULL AND p.tenant_id = %s.tenant_id AND p.creator_user_id = %s.creator_user_id", strconv.Quote(models.SiteProject{}.TableName()), stationTable, stationTable, stationTable)).
			Where(fmt.Sprintf("%s.root_project_id IN ? AND %s.tenant_id = ? AND %s.creator_user_id = ?", stationTable, stationTable, stationTable), rootIDs, l.TenantId, l.UserId).
			Group(stationTable + ".root_project_id")
		if err := fit.HandleGormQueryError(stationQuery.Find(&counts).Error); err != nil {
			flog.Error("SiteProjectList city station counts failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		}
		for _, count := range counts {
			stationCounts[fmt.Sprint(count["root_project_id"])] = count
		}
	}
	for _, row := range rows {
		row["city_station_count"] = int64(0)
		row["published_city_station_count"] = int64(0)
		if count, ok := stationCounts[fmt.Sprint(row["id"])]; ok {
			row["city_station_count"] = count["city_station_count"]
			row["published_city_station_count"] = count["published_city_station_count"]
		}
		pageCount, blockCount := 0, 0
		switch draftData := row["draft_data"].(type) {
		case string:
			if draft, err := render.ParseDraft(draftData); err == nil {
				pageCount = len(draft.Pages)
				for _, page := range draft.Pages {
					blockCount += len(page.Blocks)
				}
			}
		case []byte:
			if draft, err := render.ParseDraft(string(draftData)); err == nil {
				pageCount = len(draft.Pages)
				for _, page := range draft.Pages {
					blockCount += len(page.Blocks)
				}
			}
		}
		delete(row, "draft_data")
		row["page_count"] = pageCount
		row["block_count"] = blockCount
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// GetSiteProject 获取站点项目
func (l *SiteLogic) GetSiteProject(id uint) (any, error) {
	var project models.SiteProject
	projectTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", id, l.UserId).First(&project))
	if err != nil {
		flog.Error("GetSiteProject failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if projectTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}

	var draftData any = map[string]any{}
	if project.DraftData != "" && project.DraftData != "{}" {
		_ = json.Unmarshal([]byte(project.DraftData), &draftData)
	}

	dynamicData, dynamicErr := sitecontent.ParseDynamic(project.DynamicData)
	if dynamicErr != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "动态配置读取失败", dynamicErr)
	}
	mediaPreviewURLs := make(map[string]string)
	if draft, parseErr := render.ParseDraft(project.DraftData); parseErr == nil {
		keys := render.CollectMediaKeys(draft, &render.SiteMeta{
			LogoImageKey: project.LogoImageKey,
			FaviconKey:   project.FaviconKey,
		})
		for _, key := range keys {
			if previewURL := l.siteMediaPreviewURL(key); previewURL != "" {
				mediaPreviewURLs[key] = previewURL
			}
		}
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"id": project.ID, "name": project.Name, "slug": project.Slug, "site_type": project.SiteType,
		"template_code": project.TemplateCode, "source_template_id": project.SourceTemplateID, "template_name": project.TemplateName, "template_source": project.TemplateSource, "template_dynamic_data": json.RawMessage(project.TemplateDynamicData), "knowledge_base_id": project.KnowledgeBaseID, "current_revision_id": project.CurrentRevisionID, "published_revision_id": project.PublishedRevisionID,
		"logo_text": project.LogoText, "logo_image_key": project.LogoImageKey, "logo_image_url": mediaPreviewURLs[project.LogoImageKey],
		"favicon_key": project.FaviconKey, "favicon_url": mediaPreviewURLs[project.FaviconKey], "media_preview_urls": mediaPreviewURLs,
		"seo_title": project.SeoTitle, "seo_description": project.SeoDescription,
		"contact_button_text": project.ContactButtonText, "primary_color": project.PrimaryColor, "visual_style": project.VisualStyle,
		"draft_data": draftData, "dynamic_data": dynamicData, "created_at": project.CreatedAt, "updated_at": project.UpdatedAt,
	}}, nil
}

// UpdateSiteProject 编辑站点项目
func (l *SiteLogic) UpdateSiteProject(id uint, req tenantuserreq.UpdateSiteProjectRequest) (any, error) {
	draftData, err := marshalOrDefault(req.DraftData, "{}")
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "草稿数据格式错误")
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		var project models.SiteProject
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, dynamic_data").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&project).Error); err != nil {
			return err
		}
		if project.ID == 0 {
			return errSiteDeleteNotFound
		}
		dynamicRaw := project.DynamicData
		if len(req.DynamicData) > 0 {
			dynamicRaw = string(req.DynamicData)
		}
		dynamicRaw, err := l.validateSiteDynamic(tx, id, draftData, dynamicRaw)
		if err != nil {
			return err
		}
		result := tx.Model(&models.SiteProject{}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Updates(map[string]any{
			"name": req.Name, "site_type": req.SiteType, "template_code": req.TemplateCode,
			"logo_text": req.LogoText, "logo_image_key": req.LogoImageKey, "favicon_key": req.FaviconKey,
			"seo_title": req.SeoTitle, "seo_description": req.SeoDescription,
			"contact_button_text": req.ContactButtonText, "primary_color": req.PrimaryColor,
			"visual_style": req.VisualStyle, "draft_data": draftData, "dynamic_data": dynamicRaw,
		})
		if err := fit.HandleGormQueryError(result.Error); err != nil {
			return err
		}
		if result.RowsAffected != 1 {
			return errSiteDeleteStateChanged
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errSiteDeleteNotFound) {
			return fres.ClientErrResp(bizcode.RecordNotFound, err.Error())
		}
		if errors.Is(err, errSiteDynamic) || errors.Is(err, errSiteDeleteStateChanged) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		flog.Error("UpdateSiteProject failed", zap.Uint("projectId", id), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "编辑成功"}, nil
}

// CreateSiteBuild 构建站点（基于项目当前草稿排队，构建成功才产生版本）
func (l *SiteLogic) CreateSiteBuild(projectID uint, idempotencyKey string, req tenantuserreq.CreateSiteBuildRequest) (any, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		return fres.ClientErrResp(fres.StatusClientErr, "幂等键不能为空且不能超过128字节")
	}

	var existing models.SiteBuild
	_, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("tenant_id = ? AND creator_user_id = ? AND idempotency_key = ?", l.TenantId, l.UserId, idempotencyKey).First(&existing))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "构建失败")
	}
	if existing.ID > 0 {
		if !sameBuildRequest(existing, projectID, req) {
			return fres.ClientErrResp(fres.StatusClientErr, "幂等键已用于其他构建请求")
		}
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "已提交", Result: fit.H{"id": existing.ID, "status": existing.Status}}, nil
	}
	if err := billing.EnsureSiteBuildStorage(l.Ctx, l.TenantId, l.UserId); err != nil {
		if err.Error() == "云空间剩余不足10KB，请清理或扩容" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		flog.Error("[build] check site build storage failed", zap.Uint("userId", l.UserId), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "云空间校验失败，请稍后重试")
	}

	var build models.SiteBuild
	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", fmt.Sprintf("site_build:%s:%d:%s", l.TenantId, l.UserId, idempotencyKey)).Error); err != nil {
			return err
		}
		var project models.SiteProject
		projectTx, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, name, slug, site_type, knowledge_base_id, logo_text, logo_image_key, favicon_key, seo_title, seo_description, contact_button_text, primary_color, visual_style, draft_data, dynamic_data").
			Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", projectID, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if projectTx.RowsAffected == 0 {
			return errSiteDeleteNotFound
		}
		var duplicate models.SiteBuild
		if err := fit.HandleGormQueryError(tx.Where("tenant_id = ? AND creator_user_id = ? AND idempotency_key = ?", l.TenantId, l.UserId, idempotencyKey).Take(&duplicate).Error); err != nil {
			return err
		}
		if duplicate.ID > 0 {
			if !sameBuildRequest(duplicate, projectID, req) {
				return fmt.Errorf("幂等键已用于其他构建请求")
			}
			build = duplicate
			return nil
		}
		var active int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("project_id = ? AND status NOT IN ?", projectID, []bizstatus.SiteBuildStatus{bizstatus.SiteBuildCompleted, bizstatus.SiteBuildFailed, bizstatus.SiteBuildCancelled}).Count(&active).Error); err != nil {
			return err
		}
		if active > 0 {
			return fmt.Errorf("站点已有进行中的构建")
		}
		draft, err := render.ParseDraft(project.DraftData)
		if err != nil || len(draft.Pages) == 0 {
			return fmt.Errorf("EMPTY_DRAFT")
		}
		dynamicRaw, err := l.validateSiteDynamic(tx, project.ID, project.DraftData, project.DynamicData)
		if err != nil {
			return err
		}
		dynamicData, err := sitecontent.ParseDynamic(dynamicRaw)
		if err != nil {
			return fmt.Errorf("%w: %s", errSiteDynamic, err)
		}
		knowledgeBaseID := req.KnowledgeBaseID
		if knowledgeBaseID == nil {
			knowledgeBaseID = project.KnowledgeBaseID
		}
		input := sitegen.BuildInput{
			ProjectID: project.ID, TenantID: l.TenantId, CreatorUserID: l.UserId,
			Meta: render.SiteMeta{
				Name: project.Name, Slug: project.Slug, SiteType: project.SiteType,
				LogoText: project.LogoText, LogoImageKey: project.LogoImageKey, FaviconKey: project.FaviconKey,
				SeoTitle: project.SeoTitle, SeoDescription: project.SeoDescription, ContactButtonText: project.ContactButtonText,
				PrimaryColor: project.PrimaryColor, VisualStyle: project.VisualStyle,
			},
			Draft: *draft, Dynamic: dynamicData, RequestedInstructions: req.RequestedInstructions,
		}
		var station models.SiteCityStation
		stationTx, stationErr := fit.HandleGormQueryErrorFromTx(tx.Where("station_project_id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).Take(&station))
		if stationErr != nil {
			return stationErr
		}
		if stationTx.RowsAffected > 0 {
			profile := cityprofile.Decode(station.LocalFacts)
			input.City = &sitegen.CityContext{
				RootProjectID: station.RootProjectID, CityCode: station.CityCode,
				CityName: station.CityName, CitySlug: station.CitySlug, Profile: &profile,
			}
		}
		if err := sitegen.ValidateBuildInput(input); err != nil {
			return fmt.Errorf("EMPTY_DRAFT")
		}
		inputSnapshot, err := json.Marshal(input)
		if err != nil {
			return err
		}
		knowledgeID := uint(0)
		if knowledgeBaseID != nil {
			knowledgeID = *knowledgeBaseID
		}
		knowledge, err := sitegen.LoadKnowledgeSnapshot(l.Ctx, knowledgeID, l.TenantId, l.UserId)
		if err != nil {
			return fmt.Errorf("KNOWLEDGE_SNAPSHOT: %w", err)
		}
		knowledgeSnapshot, err := json.Marshal(knowledge)
		if err != nil {
			return err
		}

		_, amount, priceErr := billing.CalcAmount(l.Ctx, l.TenantId, len(draft.Pages))
		if priceErr != nil {
			return priceErr
		}
		if balErr := billing.EnsureBalance(l.Ctx, l.UserId, amount); balErr != nil {
			return balErr
		}

		resumeExpiry := time.Now().Add(7 * 24 * time.Hour)
		build = models.SiteBuild{
			ExecutionVersion:      1,
			TotalPages:            len(draft.Pages),
			ResumeExpiresAt:       &resumeExpiry,
			ProjectID:             projectID,
			TenantID:              l.TenantId,
			CreatorUserID:         l.UserId,
			KnowledgeBaseID:       knowledgeBaseID,
			KnowledgeSnapshot:     string(knowledgeSnapshot),
			InputSnapshot:         string(inputSnapshot),
			AIMetadata:            fmt.Sprintf(`{"prompt_version":%q}`, sitegen.PromptVersion),
			Status:                bizstatus.SiteBuildPreparing,
			IdempotencyKey:        idempotencyKey,
			RequestHash:           buildRequestHash(projectID, req),
			RequestedInstructions: req.RequestedInstructions,
			DeductAmount:          amount,
			BillingStatus:         "pre_deducting",
		}
		if err := tx.Create(&build).Error; err != nil {
			return err
		}
		return tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: bizstatus.SiteBuildPreparing, Message: "构建已保存，准备账务"}).Error
	}); err != nil {
		if err == errSiteDeleteNotFound {
			return fres.ClientErrResp(bizcode.RecordNotFound, "站点项目不存在")
		}
		if errors.Is(err, errSiteDynamic) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		if err.Error() == "EMPTY_DRAFT" {
			return fres.ClientErrResp(fres.StatusClientErr, "站点内容为空，请先编辑并保存草稿")
		}
		if strings.HasPrefix(err.Error(), "KNOWLEDGE_SNAPSHOT:") {
			return fres.ClientErrResp(fres.StatusClientErr, "企业知识库不可用，请重新选择")
		}
		if err.Error() == "可用算力不足" || err.Error() == "站点已有进行中的构建" || err.Error() == "幂等键已用于其他构建请求" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		flog.Error("[build] create site build failed", zap.Uint("projectId", projectID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "构建失败", err)
	}

	l.prepareBuildDelivery(&build)

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "构建任务已提交", Result: fit.H{"id": build.ID, "status": build.Status}}, nil
}

func publishBuildRequest(build models.SiteBuild) error {
	queue, err := producer.NewSiteBuildQueue()
	if err != nil {
		return err
	}
	defer queue.Close()

	return queue.Publish(types.BuildRequestedMessage{
		BuildID:   build.ID,
		ProjectID: build.ProjectID,
		TenantID:  build.TenantID,
		UserID:    build.CreatorUserID,
	})
}

func (l *SiteLogic) markBuildFailed(buildID uint, message string) {
	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.SiteBuild{}).Where("id = ?", buildID).Updates(map[string]any{
			"status":        bizstatus.SiteBuildFailed,
			"error_code":    "PUBLISH_FAILED",
			"error_message": message,
		}).Error; err != nil {
			return err
		}
		return tx.Create(&models.SiteBuildEvent{BuildID: buildID, Status: bizstatus.SiteBuildFailed, Message: message}).Error
	}); err != nil {
		flog.Error("[mq] mark site build failed error", zap.Uint("buildId", buildID), zap.Error(err))
	}
}

func (l *SiteLogic) refundBuild(buildID, userId uint, siteName string, amount float64, reason string) {
	if amount <= 0 {
		return
	}
	result := l.PG.Model(&models.SiteBuild{}).Where("id = ? AND billing_status = ?", buildID, billingStatusPreDeducted).Updates(map[string]any{
		"billing_status": billingStatusRefunding,
		"billing_error":  "",
	})
	if err := fit.HandleGormQueryError(result.Error); err != nil || result.RowsAffected == 0 {
		return
	}
	if err := billing.ReturnDeduct(l.Ctx, userId, buildID, siteName, amount); err != nil {
		flog.Error("[billing] return pre deduct failed, need manual fix",
			zap.Uint("buildId", buildID), zap.Uint("userId", userId), zap.Float64("amount", amount), zap.String("reason", reason), zap.Error(err))
		_ = l.PG.Model(&models.SiteBuild{}).Where("id = ? AND billing_status = ?", buildID, billingStatusRefunding).Updates(map[string]any{"billing_error": err.Error()}).Error
		return
	}
	if err := l.PG.Model(&models.SiteBuild{}).Where("id = ? AND billing_status = ?", buildID, billingStatusRefunding).Updates(map[string]any{"billing_status": billingStatusRefunded, "billing_error": ""}).Error; err != nil {
		flog.Error("[billing] persist refund result failed", zap.Uint("buildId", buildID), zap.Error(err))
	}
}

// SiteBuildQuote 构建费用预估（基础价 + 超页加价）
func (l *SiteLogic) SiteBuildQuote(projectID uint) (any, error) {
	var project models.SiteProject
	projectTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", projectID, l.UserId).First(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if projectTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}

	pageCount := 0
	var draft map[string]any
	if json.Unmarshal([]byte(project.DraftData), &draft) == nil {
		if pages, ok := draft["pages"].([]any); ok {
			pageCount = len(pages)
		}
	}

	pricing, amount, err := billing.CalcAmount(l.Ctx, l.TenantId, pageCount)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	extraPages := pageCount - pricing.FreePages
	if extraPages < 0 {
		extraPages = 0
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"pages":            pageCount,
		"free_pages":       pricing.FreePages,
		"extra_pages":      extraPages,
		"base_price":       pricing.BasePrice,
		"extra_page_price": pricing.ExtraPagePrice,
		"amount":           amount,
	}}, nil
}

// CancelSiteBuild 取消站点构建
func (l *SiteLogic) CancelSiteBuild(id uint) (any, error) {
	var build models.SiteBuild
	buildTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).First(&build))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if buildTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "构建任务不存在")
	}
	if build.Status.IsTerminal() || build.Status == bizstatus.SiteBuildSettling {
		return fres.ClientErrResp(fres.StatusClientErr, "构建已结束或正在结算，无法取消")
	}
	if build.ExecutionVersion == 1 {
		return l.cancelRecoverableBuild(build)
	}

	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.SiteBuild{}).Where("id = ? AND status = ? AND billing_status IN ?", build.ID, build.Status, []string{billingStatusFree, billingStatusPreDeducted}).Updates(map[string]any{
			"status":        bizstatus.SiteBuildCancelled,
			"error_code":    "USER_CANCELLED",
			"error_message": "用户取消构建",
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("STATE_CHANGED")
		}
		return tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: bizstatus.SiteBuildCancelled, Message: "用户取消构建"}).Error
	}); err != nil {
		if err.Error() == "STATE_CHANGED" {
			return fres.ClientErrResp(fres.StatusClientErr, "构建状态已变化，请刷新后重试")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "取消失败")
	}

	var project models.SiteProject
	if err := fit.HandleGormQueryError(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("name").Where("id = ?", build.ProjectID).First(&project).Error); err != nil {
		flog.Error("[billing] load project for refund failed", zap.Uint("buildId", build.ID), zap.Error(err))
	} else {
		l.refundBuild(build.ID, build.CreatorUserID, project.Name, build.DeductAmount, "用户取消退回")
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "已取消"}, nil
}

// SiteRevisionList 查询站点版本列表
func (l *SiteLogic) SiteRevisionList(projectID uint) (any, error) {
	var project models.SiteProject
	projectTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", projectID, l.UserId).First(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if projectTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}

	var rows []map[string]any
	deliveredBuilds := l.PG.Model(&models.SiteBuild{}).Select("id").Where("project_id = ? AND tenant_id = ? AND status = ? AND billing_status IN ?", project.ID, l.TenantId, bizstatus.SiteBuildCompleted, []string{"free", "consumed"})
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteRevision{}).Where("build_id IN (?)", deliveredBuilds).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", project.ID, l.TenantId, l.UserId).Select("id, build_id, version, source_type, change_summary, created_at").Order("version DESC").Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows}, nil
}

// GetSiteRevision 获取站点版本
func (l *SiteLogic) GetSiteRevision(id uint) (any, error) {
	var revision models.SiteRevision
	revisionTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).First(&revision))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if revisionTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点版本不存在")
	}

	var delivered models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ? AND billing_status IN ?", revision.BuildID, l.TenantId, l.UserId, bizstatus.SiteBuildCompleted, []string{"free", "consumed"}).Take(&delivered).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	if delivered.ID == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点版本尚未完成交付")
	}
	var siteSpec any
	if err := json.Unmarshal([]byte(revision.SiteSpec), &siteSpec); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "站点版本数据异常")
	}
	var siteSettings any = fit.H{}
	if revision.SiteSettings != "" {
		if err := json.Unmarshal([]byte(revision.SiteSettings), &siteSettings); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "站点设置数据异常")
		}
	}
	dynamicData, err := sitecontent.ParseDynamic(revision.DynamicData)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "动态配置数据异常", err)
	}
	var sourceRefs any
	if err := json.Unmarshal([]byte(revision.SourceRefs), &sourceRefs); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "站点版本数据异常")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"id": revision.ID, "project_id": revision.ProjectID, "build_id": revision.BuildID, "version": revision.Version, "source_type": revision.SourceType,
		"site_spec": siteSpec, "dynamic_data": dynamicData, "site_settings": siteSettings, "source_refs": sourceRefs, "change_summary": revision.ChangeSummary, "created_at": revision.CreatedAt,
	}}, nil
}

// GetSiteBuild 获取站点构建任务
func (l *SiteLogic) GetSiteBuild(id uint) (any, error) {
	var build models.SiteBuild
	buildTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).First(&build))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if buildTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "构建任务不存在")
	}

	var events []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteBuildEvent{}).Where("build_id = ?", build.ID).Select("id, status, message, created_at").Order("id ASC").Find(&events).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	payload, err := json.Marshal(build)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	var detail map[string]any
	if err := json.Unmarshal(payload, &detail); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	detail["can_resume"], detail["resume_block_reason"] = buildResumeEligibility(l.PG, build)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"build": detail, "events": events}}, nil
}

// SiteBuildList 查询站点构建历史
func (l *SiteLogic) SiteBuildList(projectID uint) (any, error) {
	var project models.SiteProject
	projectTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", projectID, l.UserId).First(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if projectTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}

	var buildRows []models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteBuild{}).
		Where("project_id = ? AND tenant_id = ?", project.ID, l.TenantId).
		Select("id, project_id, tenant_id, creator_user_id, status, deduct_amount, billing_status, billing_error, error_message, created_at, execution_version, total_pages, saved_pages, current_page, current_operation, recovery_count, resume_expires_at, resume_from_build_id, input_snapshot, artifact_prefix").
		Order("id DESC").Limit(20).Find(&buildRows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if len(buildRows) == 0 {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": 0, "rows": []any{}}}, nil
	}

	buildIDs := make([]uint, 0, len(buildRows))
	for _, build := range buildRows {
		buildIDs = append(buildIDs, build.ID)
	}

	var versionRows []struct {
		ID      uint `gorm:"column:id"`
		BuildID uint `gorm:"column:build_id"`
		Version int  `gorm:"column:version"`
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteRevision{}).
		Where("build_id IN ?", buildIDs).
		Select("id, build_id, version").Find(&versionRows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	versionByBuild := make(map[uint]int, len(versionRows))
	revisionByBuild := make(map[uint]uint, len(versionRows))
	for _, row := range versionRows {
		versionByBuild[row.BuildID] = row.Version
		revisionByBuild[row.BuildID] = row.ID
	}

	var pageCountRows []struct {
		BuildID   uint `gorm:"column:build_id"`
		PageCount int  `gorm:"column:page_count"`
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteArtifact{}).
		Where("build_id IN ? AND artifact_type = ?", buildIDs, "html").
		Select("build_id, COUNT(*) AS page_count").Group("build_id").Find(&pageCountRows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	pageCountByBuild := make(map[uint]int, len(pageCountRows))
	for _, row := range pageCountRows {
		pageCountByBuild[row.BuildID] = row.PageCount
	}

	base := strings.TrimSuffix(viper.GetString("storage.s3.url"), "/")
	rows := make([]fit.H, 0, len(buildRows))
	for _, build := range buildRows {
		previewURL := ""
		if build.Status == bizstatus.SiteBuildCompleted {
			prefix, prefixErr := sitecontent.BuildObjectPrefix(l.UserId, project.ID, build.ID, build.ArtifactPrefix)
			if prefixErr == nil {
				previewURL = base + "/" + prefix + "index.html"
			}
		}
		canResume, blockReason := buildResumeEligibility(l.PG, build)
		rows = append(rows, fit.H{
			"total_pages": build.TotalPages, "saved_pages": build.SavedPages,
			"current_page": build.CurrentPage, "current_operation": build.CurrentOperation,
			"recovery_count": build.RecoveryCount, "resume_expires_at": build.ResumeExpiresAt,
			"resume_from_build_id": build.ResumeFromBuildID,
			"can_resume":           canResume, "resume_block_reason": blockReason, "billing_error": build.BillingError,
			"id":             build.ID,
			"status":         build.Status,
			"version":        versionByBuild[build.ID],
			"revision_id":    revisionByBuild[build.ID],
			"is_published":   project.PublishedRevisionID != nil && *project.PublishedRevisionID == revisionByBuild[build.ID],
			"deduct_amount":  build.DeductAmount,
			"billing_status": build.BillingStatus,
			"error_message":  build.ErrorMessage,
			"page_count":     pageCountByBuild[build.ID],
			"preview_url":    previewURL,
			"created_at":     build.CreatedAt,
		})
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": len(rows), "rows": rows}}, nil
}

// SiteArtifactList 查询站点构建产物
func (l *SiteLogic) SiteArtifactList(projectID uint) (any, error) {
	var project models.SiteProject
	projectTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND creator_user_id = ?", projectID, l.UserId).First(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if projectTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}

	var rows []map[string]any
	deliveredBuilds := l.PG.Model(&models.SiteBuild{}).Select("id").Where("project_id = ? AND tenant_id = ? AND status = ? AND billing_status IN ?", project.ID, l.TenantId, bizstatus.SiteBuildCompleted, []string{"free", "consumed"})
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteArtifact{}).Where("build_id IN (?)", deliveredBuilds).Where("project_id = ? AND tenant_id = ?", project.ID, l.TenantId).Select("id, build_id, artifact_type, storage_key, checksum, created_at").Order("id DESC").Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	base := strings.TrimSuffix(viper.GetString("storage.s3.url"), "/")
	for _, row := range rows {
		row["access_url"] = base + "/" + row["storage_key"].(string)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows}, nil
}

// DownloadSiteBuild 打包下载构建产物 ZIP
func (l *SiteLogic) DownloadSiteBuild(c *gin.Context, buildID uint) {
	var build models.SiteBuild
	buildTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, project_id, status, billing_status, artifact_prefix").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", buildID, l.TenantId, l.UserId).First(&build))
	if err != nil || buildTx.RowsAffected == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "构建任务不存在"})
		return
	}
	if build.Status != bizstatus.SiteBuildCompleted || (build.BillingStatus != "free" && build.BillingStatus != "consumed") {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "构建未完成，无法下载"})
		return
	}

	var artifacts []models.SiteArtifact
	if err := fit.HandleGormQueryError(l.PG.Select("storage_key").
		Where("build_id = ? AND tenant_id = ?", buildID, l.TenantId).
		Order("id ASC").Find(&artifacts).Error); err != nil {
		flog.Error("[site] load build artifacts failed", zap.Uint("buildId", buildID), zap.Error(err))
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "获取构建产物失败"})
		return
	}
	if len(artifacts) == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "构建产物不存在"})
		return
	}

	prefix, prefixErr := sitecontent.BuildObjectPrefix(l.UserId, build.ProjectID, build.ID, build.ArtifactPrefix)
	if prefixErr != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "构建产物路径异常"})
		return
	}
	if build.ArtifactPrefix == "" && !strings.HasPrefix(artifacts[0].StorageKey, prefix) {
		prefix = fmt.Sprintf("sites/%d/builds/%d/", build.ProjectID, build.ID)
	}
	hasScript := false
	for _, artifact := range artifacts {
		if !strings.HasPrefix(artifact.StorageKey, prefix) {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "构建产物路径异常"})
			return
		}
		relative := strings.TrimPrefix(artifact.StorageKey, prefix)
		if relative == "" || strings.HasPrefix(relative, "/") || strings.ContainsAny(relative, "\\\\\x00") {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "构建产物路径异常"})
			return
		}
		for _, part := range strings.Split(relative, "/") {
			if part == "" || part == "." || part == ".." {
				fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "构建产物路径异常"})
				return
			}
		}
		if strings.HasSuffix(relative, ".js") {
			hasScript = true
		}
	}
	bucket := viper.GetString("storage.s3.bucket")

	filename := fmt.Sprintf("site-%d-build-%d.zip", build.ProjectID, build.ID)
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Status(http.StatusOK)

	zipWriter := zip.NewWriter(c.Writer)
	defer zipWriter.Close()
	if hasScript {
		entry, err := zipWriter.Create("DEPLOYMENT.txt")
		if err != nil {
			flog.Warn("[site] zip deployment instructions failed", zap.Error(err))
			return
		}
		if _, err := io.WriteString(entry, "本构建包含AI页面脚本。HTML与JS分别存储，发布时由sitehost装配受控脚本及CSP。\n动态轮播与文章依赖原项目的内容服务、revision绑定和素材地址；本ZIP不是脱机站点，不可只解压到静态服务器宣称完整部署。\n请通过站点项目发布/回滚流程使用登记版本；不要直接放开HTML脚本规则或复制后台Token到网页。\n"); err != nil {
			flog.Warn("[site] zip deployment instructions failed", zap.Error(err))
			return
		}
	}
	for _, artifact := range artifacts {
		relative := strings.TrimPrefix(artifact.StorageKey, prefix)
		getOut, err := oss.Client.GetObject(l.Ctx, &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(artifact.StorageKey),
		})
		if err != nil {
			flog.Warn("[site] download artifact skipped", zap.String("key", artifact.StorageKey), zap.Error(err))
			continue
		}
		entry, err := zipWriter.Create(relative)
		if err == nil {
			_, err = io.Copy(entry, getOut.Body)
		}
		_ = getOut.Body.Close()
		if err != nil {
			flog.Warn("[site] zip artifact skipped", zap.String("key", artifact.StorageKey), zap.Error(err))
		}
	}
}

func (l *SiteLogic) siteMediaPreviewURL(storageKey string) string {
	storageKey = strings.TrimPrefix(storageKey, "/")
	if storageKey == "" {
		return ""
	}
	if !strings.HasPrefix(storageKey, "cloud/") {
		storageKey = fmt.Sprintf("cloud/%d/%s", l.UserId, storageKey)
	}
	return strings.TrimSuffix(viper.GetString("storage.s3.url"), "/") + "/" + storageKey
}

func marshalOrDefault(value any, fallback string) (string, error) {
	if value == nil {
		return fallback, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
