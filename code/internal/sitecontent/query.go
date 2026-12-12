package sitecontent

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
)

const ProjectTable = "site_project"
const CarouselGroupTable = "site_carousel_group"
const CarouselItemTable = "site_carousel_item"
const ArticleCategoryTable = "site_article_category"
const ArticleTable = "site_article"

type ArticleSnapshot struct {
	CategoryID     uint   `json:"category_id"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	CoverURL       string `json:"cover_url"`
	HTML           string `json:"html"`
	SeoTitle       string `json:"seo_title"`
	SeoDescription string `json:"seo_description"`
	PublishedAt    string `json:"published_at"`
}

func QuerySiteModuleData(ctx context.Context, db *gorm.DB, projectID uint, tenantID string, userID uint, module Module, page int) (any, error) {
	if projectID == 0 || tenantID == "" || userID == 0 || !module.Visible {
		return nil, fmt.Errorf("模块不可读取")
	}
	if page < 1 || page > 10000 {
		return nil, fmt.Errorf("分页参数无效")
	}
	if page != 1 && (module.Type == "carousel" || !module.Config.Pagination) {
		return nil, fmt.Errorf("模块未启用分页")
	}
	pageSize := module.EffectivePageSize()
	owner := "project_id = ? AND tenant_id = ? AND creator_user_id = ? AND deleted_at IS NULL"
	projectCount, err := sqlutil.Count(db.WithContext(ctx).Table(ProjectTable).Where("id = ? AND tenant_id = ? AND creator_user_id = ? AND deleted_at IS NULL", projectID, tenantID, userID))
	if err != nil {
		return nil, err
	}
	if projectCount != 1 {
		return nil, fmt.Errorf("站点项目不存在")
	}
	var total int64
	rows := []map[string]any{}
	switch module.Type {
	case "carousel":
		groupCount, err := sqlutil.Count(db.WithContext(ctx).Table(CarouselGroupTable).Where(owner, projectID, tenantID, userID).Where("id = ? AND archived = false", module.Config.CarouselGroupID))
		if err != nil {
			return nil, err
		}
		if groupCount != 1 {
			return nil, fmt.Errorf("轮播组不可读取")
		}
		query := db.WithContext(ctx).Table(CarouselItemTable).Where(owner, projectID, tenantID, userID).Where("group_id = ? AND enabled = true AND (((media_type = 'image' OR media_type = '') AND image_url <> '') OR (media_type = 'video' AND video_url <> ''))", module.Config.CarouselGroupID)
		if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
			return nil, err
		}
		if err := fit.HandleGormQueryError(query.Select("id, title, CASE WHEN media_type = '' THEN 'image' ELSE media_type END AS media_type, CASE WHEN media_type = 'video' THEN video_url ELSE image_url END AS media_url, CASE WHEN media_type = 'video' THEN '' ELSE image_url END AS image_url, link_url").Order("sort_order ASC, id ASC").Find(&rows).Error); err != nil {
			return nil, err
		}
		pageSize = len(rows)
	case "article_list":
		categoryCount, err := sqlutil.Count(db.WithContext(ctx).Table(ArticleCategoryTable).Where(owner, projectID, tenantID, userID).Where("id = ? AND archived = false", module.Config.CategoryID))
		if err != nil {
			return nil, err
		}
		if categoryCount != 1 {
			return nil, fmt.Errorf("文章分类不可读取")
		}
		query := db.WithContext(ctx).Table(ArticleTable).Where(owner, projectID, tenantID, userID).Where("status = ? AND published_snapshot->>'category_id' = ?", "published", strconv.FormatUint(uint64(module.Config.CategoryID), 10))
		if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
			return nil, err
		}
		if err := fit.HandleGormQueryError(query.Select("id, published_snapshot->>'title' AS title, published_snapshot->>'summary' AS summary, published_snapshot->>'cover_url' AS cover_url, published_snapshot->>'published_at' AS published_at").Order(ArticleTable + ".published_at DESC, " + ArticleTable + ".id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error); err != nil {
			return nil, err
		}
		for _, row := range rows {
			row["url"] = fmt.Sprintf("/articles/%v/", row["id"])
		}
	default:
		return nil, fmt.Errorf("不支持的动态模块类型")
	}
	return fit.H{"total": total, "rows": rows, "page": page, "page_size": pageSize}, nil
}

func DecodeArticleSnapshot(raw string) (ArticleSnapshot, error) {
	var snapshot ArticleSnapshot
	if len(raw) > 2<<20 {
		return snapshot, fmt.Errorf("文章快照超过限制")
	}
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return snapshot, err
	}
	return snapshot, nil
}
