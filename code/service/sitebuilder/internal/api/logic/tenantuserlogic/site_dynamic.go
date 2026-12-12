package tenantuserlogic

import (
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var errSiteDynamic = errors.New("动态配置无效")

func (l *SiteLogic) validateSiteDynamic(tx *gorm.DB, projectID uint, draftRaw, dynamicRaw string) (string, error) {
	data, err := sitecontent.ParseDynamic(dynamicRaw)
	if err != nil {
		return "", fmt.Errorf("%w: %s", errSiteDynamic, err)
	}
	draft, err := render.ParseDraft(draftRaw)
	if err != nil {
		return "", fmt.Errorf("%w: 草稿数据格式错误", errSiteDynamic)
	}
	pages := make([]sitecontent.Page, 0, len(draft.Pages))
	for _, page := range draft.Pages {
		entry := sitecontent.Page{ID: page.ID}
		for _, block := range page.Blocks {
			entry.Blocks = append(entry.Blocks, sitecontent.Block{ID: block.ID, Visible: block.Visible})
		}
		pages = append(pages, entry)
	}
	if err := sitecontent.ValidateDynamic(data, pages); err != nil {
		return "", fmt.Errorf("%w: %s", errSiteDynamic, err)
	}
	for _, page := range data.Pages {
		for _, module := range page.Modules {
			var query *gorm.DB
			if module.Type == "carousel" {
				query = tx.Model(&models.SiteCarouselGroup{}).Where("id = ?", module.Config.CarouselGroupID)
			} else {
				query = tx.Model(&models.SiteArticleCategory{}).Where("id = ?", module.Config.CategoryID)
			}
			query = query.Where("project_id = ? AND tenant_id = ? AND creator_user_id = ? AND archived = false", projectID, l.TenantId, l.UserId)
			count, err := sqlutil.Count(query)
			if err != nil {
				return "", err
			}
			if count != 1 {
				return "", fmt.Errorf("%w: 模块%s的内容来源不存在、已归档或不属于当前项目", errSiteDynamic, module.ID)
			}
		}
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
