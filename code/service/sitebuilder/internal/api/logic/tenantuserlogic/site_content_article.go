package tenantuserlogic

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"golang.org/x/net/html"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (l *SiteLogic) ownedSiteArticle(tx *gorm.DB, id uint) (*models.SiteArticle, error) {
	var row models.SiteArticle
	result, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, project_id, category_id, title, summary, cover_key, markdown, seo_title, seo_description, status, published_snapshot, published_at, media_state, media_operation_id, media_operations, updated_at").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&row))
	if err != nil {
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, contentMissing("文章不存在")
	}
	return &row, nil
}

func (l *SiteLogic) checkArticleCategory(tx *gorm.DB, projectID, categoryID uint) error {
	var category models.SiteArticleCategory
	result, err := fit.HandleGormQueryErrorFromTx(l.contentOwned(tx, &models.SiteArticleCategory{}, projectID).Select("id").Where("id = ? AND archived = false", categoryID).Take(&category))
	if err != nil {
		return err
	}
	if result.RowsAffected == 0 {
		return contentInvalid("文章分类不存在、已停用或不属于当前项目")
	}
	return nil
}

// SiteArticleList 查询文章列表
func (l *SiteLogic) SiteArticleList(projectID uint, req tenantuserreq.QuerySiteContentRequest) (any, error) {
	if err := l.contentProject(l.PG, projectID); err != nil {
		return contentResponse(err, nil)
	}
	query := l.contentOwned(l.PG, &models.SiteArticle{}, projectID)
	if req.Name != "" {
		query = query.Where("title ILIKE ?", "%"+req.Name+"%")
	}
	if req.CategoryID != 0 {
		query = query.Where("category_id = ?", req.CategoryID)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return contentResponse(err, nil)
	}
	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Select("id, project_id, category_id, title, summary, cover_key, status, media_state, published_at, created_at, updated_at").Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		return contentResponse(err, nil)
	}
	for _, row := range rows {
		key, _ := row["cover_key"].(string)
		row["cover_url"] = l.siteMediaPreviewURL(key)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// GetSiteArticle 获取文章详情
func (l *SiteLogic) GetSiteArticle(id uint) (any, error) {
	row, err := l.ownedSiteArticle(l.PG, id)
	if err != nil {
		return contentResponse(err, nil)
	}
	if err := l.contentProject(l.PG, row.ProjectID); err != nil {
		return contentResponse(err, nil)
	}
	var snapshot map[string]any
	if err := json.Unmarshal([]byte(row.PublishedSnapshot), &snapshot); err != nil {
		return contentResponse(err, nil)
	}
	return contentResponse(nil, fit.H{"id": row.ID, "project_id": row.ProjectID, "category_id": row.CategoryID, "title": row.Title, "summary": row.Summary, "cover_key": row.CoverKey, "cover_url": l.siteMediaPreviewURL(row.CoverKey), "markdown": row.Markdown, "seo_title": row.SeoTitle, "seo_description": row.SeoDescription, "status": row.Status, "published_snapshot": snapshot, "published_at": row.PublishedAt, "media_state": row.MediaState})
}

func (l *SiteLogic) renderContentMarkdown(markdown string) (*html.Node, []string, error) {
	var rendered bytes.Buffer
	md := goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough))
	if err := md.Convert([]byte(markdown), &rendered); err != nil {
		return nil, nil, err
	}
	root, err := html.Parse(strings.NewReader(rendered.String()))
	if err != nil {
		return nil, nil, err
	}
	keys := []string{}
	seen := map[string]bool{}
	var walk func(*html.Node) error
	walk = func(node *html.Node) error {
		if node.Type == html.ElementNode {
			for _, attr := range node.Attr {
				if node.Data == "img" && attr.Key == "src" {
					key, err := l.contentCloudImageKey(attr.Val)
					if err != nil {
						return err
					}
					if !seen[key] {
						keys = append(keys, key)
						seen[key] = true
					}
				}
				if node.Data == "a" && attr.Key == "href" && !strings.HasPrefix(attr.Val, "#") && !validContentLink(attr.Val) {
					return contentInvalid("文章包含不安全或不支持的链接")
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, nil, err
	}
	return root, keys, nil
}

// SaveSiteArticle 保存文章草稿
func (l *SiteLogic) SaveSiteArticle(projectID uint, req tenantuserreq.SaveSiteArticleRequest) (any, error) {
	if len(req.Markdown) > 1<<20 {
		return contentResponse(contentInvalid("文章正文超过1MB"), nil)
	}
	_, keys, err := l.renderContentMarkdown(req.Markdown)
	if err != nil {
		return contentResponse(err, nil)
	}
	if req.CoverKey != "" {
		keys = append(keys, req.CoverKey)
	}
	if _, err := l.contentCloudKeys(keys); err != nil {
		return contentResponse(err, nil)
	}
	id := req.ID
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, projectID); err != nil {
			return err
		}
		if err := l.checkArticleCategory(tx, projectID, req.CategoryID); err != nil {
			return err
		}
		if id == 0 {
			row := models.SiteArticle{ProjectID: projectID, TenantID: l.TenantId, CreatorUserID: l.UserId, CategoryID: req.CategoryID, Title: req.Title, Summary: req.Summary, CoverKey: req.CoverKey, Markdown: req.Markdown, SeoTitle: req.SeoTitle, SeoDescription: req.SeoDescription, Status: "draft", PublishedSnapshot: "{}", MediaState: "idle", MediaOperations: "[]"}
			if err := fit.HandleGormQueryError(tx.Create(&row).Error); err != nil {
				return err
			}
			id = row.ID
			return nil
		}
		update := l.contentOwned(tx, &models.SiteArticle{}, projectID).Where("id = ? AND media_state = 'idle'", id).Updates(map[string]any{"category_id": req.CategoryID, "title": req.Title, "summary": req.Summary, "cover_key": req.CoverKey, "markdown": req.Markdown, "seo_title": req.SeoTitle, "seo_description": req.SeoDescription})
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return contentInvalid("文章不存在或素材仍在处理中，请先补偿素材")
		}
		return nil
	})
	return contentResponse(err, fit.H{"id": id})
}

// PublishSiteArticle 发布文章
func (l *SiteLogic) PublishSiteArticle(id uint) (any, error) {
	row, err := l.ownedSiteArticle(l.PG, id)
	if err != nil {
		return contentResponse(err, nil)
	}
	if err := l.recoverContentMedia(&models.SiteArticle{}, id, row.ProjectID); err != nil {
		return contentResponse(err, nil)
	}
	token, err := contentMediaToken()
	if err != nil {
		return contentResponse(err, nil)
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, row.ProjectID); err != nil {
			return err
		}
		current, err := l.ownedSiteArticle(tx, id)
		if err != nil {
			return err
		}
		if err := l.checkArticleCategory(tx, current.ProjectID, current.CategoryID); err != nil {
			return err
		}
		if current.MediaState != "idle" {
			return contentInvalid("文章素材正在处理中")
		}
		row = current
		update := l.contentOwned(tx, &models.SiteArticle{}, row.ProjectID).Where("id = ? AND media_state = 'idle'", id).Updates(map[string]any{"media_state": "preparing", "media_operation_id": token, "media_operations": "[]"})
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return contentInvalid("文章素材状态已变化")
		}
		return nil
	})
	if err != nil {
		return contentResponse(err, nil)
	}
	run := &contentMediaRun{model: &models.SiteArticle{}, id: id, projectID: row.ProjectID, token: token}
	document, keys, err := l.renderContentMarkdown(row.Markdown)
	urls := map[string]string{}
	if err == nil {
		for _, key := range keys {
			urls[key], err = l.copyContentImage(run, key)
			if err != nil {
				break
			}
		}
	}
	var coverURL string
	if err == nil {
		coverURL, err = l.copyContentImage(run, row.CoverKey)
	}
	var body string
	if err == nil {
		var rewrite func(*html.Node) error
		rewrite = func(node *html.Node) error {
			if node.Type == html.ElementNode && node.Data == "img" {
				for i := range node.Attr {
					if node.Attr[i].Key != "src" {
						continue
					}
					key, err := l.contentCloudImageKey(node.Attr[i].Val)
					if err != nil {
						return err
					}
					if urls[key] == "" {
						return contentInvalid("正文图片未完成固化")
					}
					node.Attr[i].Val = urls[key]
				}
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if err := rewrite(child); err != nil {
					return err
				}
			}
			return nil
		}
		err = rewrite(document)
		if err == nil {
			var rendered bytes.Buffer
			err = html.Render(&rendered, document)
			if err == nil {
				body = bluemonday.UGCPolicy().Sanitize(rendered.String())
			}
		}
	}
	if err == nil {
		now := time.Now().UTC()
		snapshot, marshalErr := json.Marshal(fit.H{"category_id": row.CategoryID, "title": row.Title, "summary": row.Summary, "cover_url": coverURL, "html": body, "seo_title": row.SeoTitle, "seo_description": row.SeoDescription, "published_at": now})
		err = marshalErr
		if err == nil && len(snapshot) > 2<<20 {
			err = contentInvalid("文章发布快照超过2MB，请缩短正文后重试")
		}
		if err == nil {
			err = l.PG.Transaction(func(tx *gorm.DB) error {
				if _, err := l.lockContentProject(tx, row.ProjectID); err != nil {
					return err
				}
				if err := l.checkArticleCategory(tx, row.ProjectID, row.CategoryID); err != nil {
					return err
				}
				update := l.contentOwned(tx, &models.SiteArticle{}, row.ProjectID).Where("id = ? AND media_state = 'preparing' AND media_operation_id = ?", id, token).Updates(map[string]any{"published_snapshot": string(snapshot), "published_at": now, "status": "published", "media_state": "idle", "media_operation_id": "", "media_operations": "[]"})
				if err := fit.HandleGormQueryError(update.Error); err != nil {
					return err
				}
				if update.RowsAffected != 1 {
					return contentInvalid("文章发布状态已变化")
				}
				return nil
			})
		}
	}
	if err != nil {
		l.markContentMediaFailed(run)
	}
	return contentResponse(err, fit.H{"id": id})
}

// UnpublishSiteArticle 下架文章
func (l *SiteLogic) UnpublishSiteArticle(id uint) (any, error) {
	row, err := l.ownedSiteArticle(l.PG, id)
	if err != nil {
		return contentResponse(err, nil)
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, row.ProjectID); err != nil {
			return err
		}
		update := l.contentOwned(tx, &models.SiteArticle{}, row.ProjectID).Where("id = ? AND media_state = 'idle'", id).Update("status", "offline")
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return contentInvalid("文章素材正在处理中，请稍后下架")
		}
		return nil
	})
	return contentResponse(err, nil)
}

// ReconcileSiteArticleMedia 补偿文章素材
func (l *SiteLogic) ReconcileSiteArticleMedia(id uint) (any, error) {
	row, err := l.ownedSiteArticle(l.PG, id)
	if err != nil {
		return contentResponse(err, nil)
	}
	return contentResponse(l.recoverContentMedia(&models.SiteArticle{}, id, row.ProjectID), nil)
}
