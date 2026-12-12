package logic

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/models"
)

const sitemapPageSize = 1000

var brandColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type articleSnapshot = sitecontent.ArticleSnapshot

type articleProjection struct {
	ID                uint       `gorm:"column:id"`
	PublishedSnapshot string     `gorm:"column:published_snapshot"`
	PublishedAt       *time.Time `gorm:"column:published_at"`
}

type publishedSettings struct {
	Name         string `json:"name"`
	LogoText     string `json:"logo_text"`
	LogoImageKey string `json:"logo_image_key"`
	PrimaryColor string `json:"primary_color"`
}

var articleDocument = template.Must(template.New("article").Parse(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Title}}</title><meta name="description" content="{{.Description}}"><link rel="canonical" href="{{.Canonical}}"><style>
*{box-sizing:border-box}body{margin:0;background:#f8fafc;color:#172033;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;line-height:1.75}a{color:var(--brand);text-decoration:none}header,main,footer{max-width:58rem;margin:auto;padding:1.25rem}header{display:flex;align-items:center;gap:.75rem;border-bottom:1px solid #e2e8f0}header img{height:2.5rem;max-width:12rem;object-fit:contain}article{background:white;border-radius:1rem;padding:clamp(1.25rem,4vw,3rem);overflow-wrap:anywhere}h1{font-size:clamp(1.6rem,4vw,2.5rem);line-height:1.3}time,.summary{color:#64748b}.cover,.body img{max-width:100%;height:auto;border-radius:.5rem}.body pre,.body table{display:block;overflow-x:auto}.body pre{background:#f1f5f9;padding:1rem}.body blockquote{border-left:.2rem solid var(--brand);margin:1rem 0;padding:.5rem 1rem;background:#f8fafc}footer{color:#64748b;font-size:.875rem}
</style></head><body style="--brand:{{.Color}}"><header><a href="/">{{if .LogoURL}}<img src="{{.LogoURL}}" alt="{{.Brand}}">{{else}}{{.Brand}}{{end}}</a></header><main><p><a href="/">返回首页</a></p><article><h1>{{.Article.Title}}</h1>{{if .Date}}<time>{{.Date}}</time>{{end}}{{if .Article.Summary}}<p class="summary">{{.Article.Summary}}</p>{{end}}{{if .CoverURL}}<img class="cover" src="{{.CoverURL}}" alt="">{{end}}<div class="body">{{.Body}}</div></article></main><footer>{{.Brand}}</footer></body></html>`))

// Article 获取已发布文章
func (l *SiteLogic) Article(published types.PublishedBuild, id uint, host string, redirect bool) (types.Document, error) {
	var result types.Document
	var row articleProjection
	err := fit.HandleGormQueryError(l.PG.Table(models.SiteArticle{}.TableName()).
		Select("id, published_snapshot, published_at").
		Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ? AND deleted_at IS NULL", id, published.ProjectID, published.TenantID, published.CreatorUserID, "published").
		Limit(1).Find(&row).Error)
	if err != nil {
		return result, types.Unavailable(err)
	}
	if row.ID == 0 {
		return result, types.NotFound()
	}
	if redirect {
		return types.Document{Redirect: fmt.Sprintf("/articles/%d/", id)}, nil
	}
	snapshot, err := sitecontent.DecodeArticleSnapshot(row.PublishedSnapshot)
	if err != nil || snapshot.Title == "" {
		return result, types.Unavailable(err)
	}
	var settings publishedSettings
	if err := json.Unmarshal([]byte(published.SiteSettings), &settings); err != nil {
		return result, types.Unavailable(err)
	}
	color := settings.PrimaryColor
	if !brandColorPattern.MatchString(color) {
		color = "#2563eb"
	}
	brand := settings.LogoText
	if brand == "" {
		brand = settings.Name
	}
	title := snapshot.SeoTitle
	if title == "" {
		title = snapshot.Title
	}
	description := snapshot.SeoDescription
	if description == "" {
		description = snapshot.Summary
	}
	date := ""
	if row.PublishedAt != nil {
		date = row.PublishedAt.Format("2006-01-02")
	}
	logoURL := l.publishedLogo(published, settings.LogoImageKey)
	var output bytes.Buffer
	err = articleDocument.Execute(&output, struct {
		Article                                                              articleSnapshot
		Body                                                                 template.HTML
		Title, Description, Canonical, Brand, Color, Date, LogoURL, CoverURL string
	}{snapshot, template.HTML(snapshot.HTML), title, description, "https://" + strings.ToLower(host) + fmt.Sprintf("/articles/%d/", id), brand, color, date, logoURL, l.trustedContentMedia(snapshot.CoverURL, published)})
	if err != nil {
		return result, types.Unavailable(err)
	}
	return types.Document{
		Body: output.Bytes(), ContentType: "text/html; charset=utf-8",
		CSP:            "default-src 'none'; script-src 'none'; style-src 'unsafe-inline'; img-src " + l.contentMediaSource() + "; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'",
		ReferrerPolicy: "no-referrer",
	}, nil
}

func (l *SiteLogic) trustedContentMedia(raw string, published types.PublishedBuild) string {
	base := strings.TrimSuffix(l.Svc.MediaURL, "/")
	if l.contentMediaSource() == "'none'" || raw == "" {
		return ""
	}
	prefix := fmt.Sprintf("%s/cloud/%d/site/%d/content/", base, published.CreatorUserID, published.ProjectID)
	if !strings.HasPrefix(raw, prefix) {
		return ""
	}
	value, err := url.Parse(raw)
	if err != nil || value.User != nil || value.RawQuery != "" || value.Fragment != "" || strings.Contains(value.Path, "..") || value.RawPath != "" {
		return ""
	}
	return raw
}

func (l *SiteLogic) publishedLogo(published types.PublishedBuild, key string) string {
	if key == "" || l.contentMediaSource() == "'none'" {
		return ""
	}
	sum := sha256.Sum256([]byte(key))
	storagePath := "assets/" + hex.EncodeToString(sum[:]) + path.Ext(key)
	if _, err := l.findArtifact(published, storagePath, "asset"); err != nil {
		return ""
	}
	key, err := buildObjectKey(published, storagePath)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(l.Svc.MediaURL, "/") + "/" + key
}

type sitemapURL struct {
	Loc          string `xml:"loc"`
	LastModified string `xml:"lastmod,omitempty"`
}
type sitemapDocument struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}
type sitemapIndex struct {
	XMLName  xml.Name     `xml:"sitemapindex"`
	XMLNS    string       `xml:"xmlns,attr"`
	Sitemaps []sitemapURL `xml:"sitemap"`
}

// Sitemap 获取站点地图
func (l *SiteLogic) Sitemap(published types.PublishedBuild, host string, pagination types.Pagination) (types.Document, error) {
	var result types.Document
	base := "https://" + strings.ToLower(host)
	query := l.PG.Table(models.SiteArticle{}.TableName()).
		Where("project_id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ? AND deleted_at IS NULL", published.ProjectID, published.TenantID, published.CreatorUserID, "published")
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return result, types.Unavailable(err)
	}
	if total > sitemapPageSize && !pagination.Provided {
		index := sitemapIndex{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", Sitemaps: []sitemapURL{}}
		count := (total + sitemapPageSize - 1) / sitemapPageSize
		if count > 50000 {
			return result, &types.PublicError{Kind: types.ErrorUnavailable, Message: "sitemap capacity exceeded"}
		}
		for page := int64(1); page <= count; page++ {
			index.Sitemaps = append(index.Sitemaps, sitemapURL{Loc: fmt.Sprintf("%s/sitemap.xml?page=%d", base, page)})
		}
		body, err := xml.Marshal(index)
		if err != nil {
			return result, types.Unavailable(err)
		}
		return types.Document{Body: append([]byte(xml.Header), body...), ContentType: "application/xml; charset=utf-8"}, nil
	}
	page := int64(1)
	if pagination.Provided {
		maxPage := (total + sitemapPageSize - 1) / sitemapPageSize
		if maxPage < 1 {
			maxPage = 1
		}
		if !pagination.Valid || pagination.Page < 1 || pagination.Page > maxPage {
			return result, types.NotFound()
		}
		page = pagination.Page
	}
	document := sitemapDocument{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: []sitemapURL{}}
	if page == 1 {
		pages, err := revisionPages(published)
		if err != nil {
			return result, types.Unavailable(err)
		}
		for _, item := range pages {
			location := strings.Trim(strings.TrimSpace(item.Path), "/")
			if location == "" {
				document.URLs = append(document.URLs, sitemapURL{Loc: base + "/"})
			} else {
				document.URLs = append(document.URLs, sitemapURL{Loc: base + "/" + location + "/"})
			}
		}
	}
	var rows []map[string]any
	query = query.Select("id, published_at").Order("id ASC").Offset(int((page - 1) * sitemapPageSize)).Limit(sitemapPageSize)
	if err := fit.HandleGormQueryError(query.Find(&rows).Error); err != nil {
		return result, types.Unavailable(err)
	}
	for _, row := range rows {
		entry := sitemapURL{Loc: fmt.Sprintf("%s/articles/%v/", base, row["id"])}
		if value, ok := row["published_at"].(time.Time); ok {
			entry.LastModified = value.UTC().Format(time.RFC3339)
		}
		document.URLs = append(document.URLs, entry)
	}
	body, err := xml.Marshal(document)
	if err != nil {
		return result, types.Unavailable(err)
	}
	return types.Document{Body: append([]byte(xml.Header), body...), ContentType: "application/xml; charset=utf-8"}, nil
}
