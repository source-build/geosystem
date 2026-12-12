package logic

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/models"
)

// AnalyticsPath 获取统计页面路径
func (l *SiteLogic) AnalyticsPath(published types.PublishedBuild, raw string) (string, error) {
	if raw == "" || len(raw) > 512 || raw[0] != '/' || strings.ContainsAny(raw, "?#%\\") || strings.Contains(raw, "//") {
		return "", types.NotFound()
	}
	for _, part := range strings.Split(raw, "/") {
		if part == "." || part == ".." {
			return "", types.NotFound()
		}
	}
	if strings.HasPrefix(raw, "/articles/") {
		value := strings.TrimSuffix(strings.TrimPrefix(raw, "/articles/"), "/")
		id, err := strconv.ParseUint(value, 10, strconv.IntSize)
		if err != nil || id == 0 || strings.Contains(value, "/") {
			return "", types.NotFound()
		}
		var row struct{ ID uint }
		if err := fit.HandleGormQueryError(l.PG.Table(models.SiteArticle{}.TableName()).Select("id").Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ? AND deleted_at IS NULL", id, published.ProjectID, published.TenantID, published.CreatorUserID, "published").Limit(1).Find(&row).Error); err != nil {
			return "", types.Unavailable(err)
		}
		if row.ID == 0 {
			return "", types.NotFound()
		}
		return fmt.Sprintf("/articles/%d/", row.ID), nil
	}
	pages, err := revisionPages(published)
	if err != nil {
		return "", types.Unavailable(err)
	}
	canonical := canonicalAnalyticsPath(raw)
	for _, page := range pages {
		if page.ID != "" && canonicalAnalyticsPath(page.Path) == canonical {
			return canonical, nil
		}
	}
	return "", types.NotFound()
}

func canonicalAnalyticsPath(raw string) string {
	if raw == "/index.html" {
		return "/"
	}
	raw = strings.TrimSuffix(raw, "/index.html")
	raw = strings.Trim(raw, "/")
	if raw == "" {
		return "/"
	}
	return "/" + raw + "/"
}

// RecordVisit 记录页面访问
func (l *SiteLogic) RecordVisit(published types.PublishedBuild, visit siteanalytics.Visit) error {
	path, err := l.AnalyticsPath(published, visit.Path)
	if err != nil {
		return err
	}
	visit.Path = path
	visit.Owner = siteanalytics.Owner{ProjectID: published.ProjectID, TenantID: published.TenantID, CreatorUserID: published.CreatorUserID}
	ctx, cancel := context.WithTimeout(l.Ctx, 2*time.Second)
	defer cancel()
	if err := siteanalytics.RecordVisit(ctx, l.PG, visit); err != nil {
		return types.Unavailable(err)
	}
	return nil
}
