package sitetemplate

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/tenantuserlogic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

// Use 使用模板创建独立项目
func (l *TemplateLogic) Use(id uint, req featurereq.UseSiteTemplateRequest) (any, error) {
	req.RequestKey, req.Name, req.Slug = strings.TrimSpace(req.RequestKey), strings.TrimSpace(req.Name), strings.TrimSpace(req.Slug)
	if req.RequestKey == "" || req.Name == "" || !slugPattern.MatchString(req.Slug) || req.KnowledgeBaseID == nil || *req.KnowledgeBaseID == 0 {
		return responseError(clientError("请填写站点名称、有效标识、企业知识库和幂等键"))
	}
	digest := hashRequest(struct {
		TemplateID uint
		Request    featurereq.UseSiteTemplateRequest
	}{id, req})
	var project models.SiteProject
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", fmt.Sprintf("site-template-use:%s:%d:%s", l.TenantId, l.UserId, req.RequestKey)).Error); err != nil {
			return err
		}
		if err := fit.HandleGormQueryError(tx.Unscoped().Select("id, create_request_hash, deleted_at").Where("tenant_id = ? AND creator_user_id = ? AND create_request_key = ?", l.TenantId, l.UserId, req.RequestKey).Take(&project).Error); err != nil {
			return err
		}
		if project.ID > 0 {
			if project.CreateRequestHash != digest {
				return clientError("幂等键已用于其他项目创建请求")
			}
			if project.DeletedAt.Valid {
				return clientError("该请求创建的项目已删除，请使用新的请求键")
			}
			return nil
		}
		template, err := l.load(tx, id, true)
		if err != nil {
			return err
		}
		if !isPublic(template) {
			return clientError("模板已下架或不可使用，请重新选择")
		}
		if err := l.verifyAssets(tx, id, *template.CoverAssetID); err != nil {
			return err
		}
		snapshot, err := decodeSnapshot(template.Snapshot)
		if err != nil {
			return err
		}
		if _, err := sitegen.LoadKnowledgeSnapshot(l.Ctx, *req.KnowledgeBaseID, l.TenantId, l.UserId); err != nil {
			return clientError("企业知识库不可用，请重新选择")
		}
		draft, err := json.Marshal(snapshot.Draft)
		if err != nil {
			return err
		}
		dynamicBlueprint, err := json.Marshal(snapshot.DynamicModules)
		if err != nil {
			return err
		}
		project = models.SiteProject{TenantID: l.TenantId, CreatorUserID: l.UserId, Name: req.Name, Slug: req.Slug, SiteType: template.SiteType, TemplateCode: template.Code, SourceTemplateID: &template.ID, TemplateName: template.Name, TemplateSource: template.Source, TemplateDynamicData: string(dynamicBlueprint), CreateRequestKey: &req.RequestKey, CreateRequestHash: digest, KnowledgeBaseID: req.KnowledgeBaseID, PrimaryColor: template.PrimaryColor, VisualStyle: template.VisualStyle, ContactButtonText: "联系我们", DraftData: string(draft)}
		creator := tenantuserlogic.SiteLogic{PG: tx, Ctx: l.Ctx, Svc: l.Svc, TenantId: l.TenantId, UserId: l.UserId}
		if err := creator.InsertSiteProject(tx, &project, sitecontent.EmptyDynamicData); err != nil {
			if err.Error() == "站点标识已存在" {
				return clientError(err.Error())
			}
			return err
		}
		return nil
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": project.ID}}, nil
}

// ImportDefaults 导入默认系统模板草稿
func (l *TemplateLogic) ImportDefaults() (any, error) {
	if !l.Admin {
		return responseError(errMissing)
	}
	defaults := []struct{ Code, Name, Description, SiteType, Color, Style string }{
		{"company-standard", "企业品牌官网", "通用企业展示结构", "company", "#2563eb", "商务简约"},
		{"product-launch", "产品落地页", "通用产品介绍结构", "product", "#7c3aed", "现代科技"},
		{"solution-service", "解决方案页", "通用服务方案结构", "solution", "#0f766e", "专业可信"},
	}
	created := 0
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "site-template-import-defaults").Error); err != nil {
			return err
		}
		for _, item := range defaults {
			var existing models.SiteTemplate
			if err := fit.HandleGormQueryError(tx.Unscoped().Select("id").Where("code = ?", item.Code).Take(&existing).Error); err != nil {
				return err
			}
			if existing.ID != 0 {
				continue
			}
			project := models.SiteProject{PrimaryColor: item.Color, VisualStyle: item.Style, DraftData: `{"schema_version":1,"pages":[{"id":"home","name":"首页","path":"/","blocks":[{"id":"hero","type":"hero","visible":true},{"id":"features","type":"features","visible":true},{"id":"cases","type":"cases","visible":true},{"id":"faq","type":"faq","visible":true},{"id":"contact","type":"contact","visible":true}]}]}`, DynamicData: sitecontent.EmptyDynamicData}
			snapshot, err := makeSnapshot(project, "")
			if err != nil {
				return err
			}
			raw, err := json.Marshal(snapshot)
			if err != nil {
				return err
			}
			template := models.SiteTemplate{TenantID: l.TenantId, CreatorUserID: l.UserId, Code: item.Code, Name: item.Name, Description: item.Description, Source: "system", SiteType: item.SiteType, PrimaryColor: item.Color, VisualStyle: item.Style, Snapshot: string(raw), Status: "draft", ReviewStatus: "approved", Version: 1, RequestKey: "import-default:" + item.Code, RequestHash: hashRequest(item)}
			if err := fit.HandleGormQueryError(tx.Create(&template).Error); err != nil {
				return err
			}
			created++
		}
		return nil
	})
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "导入完成，请补充封面后上架", Result: fit.H{"created": created}}, nil
}
