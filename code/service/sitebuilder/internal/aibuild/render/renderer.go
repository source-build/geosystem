package render

import (
	"fmt"
	"html"
	"path/filepath"
	"strings"
)

type RenderedPage struct {
	StoragePath string
	HTML        string
	PageID      string
	Javascript  string
}

type Renderer struct {
	draft    *SiteDraft
	meta     *SiteMeta
	mediaURL func(key string) string
}

func NewRenderer(draft *SiteDraft, meta *SiteMeta, mediaURL func(key string) string) *Renderer {
	if mediaURL == nil {
		mediaURL = func(key string) string { return key }
	}
	return &Renderer{draft: draft, meta: meta, mediaURL: mediaURL}
}

func (r *Renderer) Render() (string, error) {
	pages, err := r.RenderPages()
	if err != nil {
		return "", err
	}
	for _, page := range pages {
		if page.StoragePath == "index.html" {
			return page.HTML, nil
		}
	}
	return "", fmt.Errorf("草稿缺少首页")
}

func (r *Renderer) RenderPages() ([]RenderedPage, error) {
	if len(r.draft.Pages) == 0 {
		return nil, fmt.Errorf("站点草稿缺少页面")
	}
	seen := make(map[string]struct{}, len(r.draft.Pages))
	pages := make([]RenderedPage, 0, len(r.draft.Pages))
	for i := range r.draft.Pages {
		page := &r.draft.Pages[i]
		storagePath, err := PageStoragePath(page.Path)
		if err != nil {
			return nil, fmt.Errorf("页面[%s]路径无效: %w", page.Name, err)
		}
		if _, exists := seen[storagePath]; exists {
			return nil, fmt.Errorf("页面路径重复: %s", page.Path)
		}
		seen[storagePath] = struct{}{}
		pages = append(pages, RenderedPage{StoragePath: storagePath, HTML: r.renderPage(page)})
	}
	return pages, nil
}

func (r *Renderer) renderPage(page *DraftPage) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"zh-CN\">\n")
	b.WriteString(r.renderHead(page))
	b.WriteString("<body>\n")
	b.WriteString(r.renderHeader(page))
	b.WriteString(r.renderMain(page))
	b.WriteString(r.renderFooter())
	b.WriteString("</body>\n</html>")
	return b.String()
}

func PageStoragePath(pagePath string) (string, error) {
	trimmed := strings.Trim(strings.TrimSpace(pagePath), "/")
	if trimmed == "" {
		return "index.html", nil
	}
	parts := strings.Split(trimmed, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("不能包含相对路径")
		}
		for _, ch := range part {
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
				return "", fmt.Errorf("只能包含字母、数字、短横线和下划线")
			}
		}
	}
	return strings.Join(parts, "/") + "/index.html", nil
}

func pageHref(currentPath, targetPath string) string {
	currentStorage, currentErr := PageStoragePath(currentPath)
	targetStorage, targetErr := PageStoragePath(targetPath)
	if currentErr != nil || targetErr != nil {
		return "#"
	}
	href, err := filepath.Rel(filepath.Dir(currentStorage), targetStorage)
	if err != nil {
		return "#"
	}
	return href
}

func (r *Renderer) homePage() *DraftPage {
	for i := range r.draft.Pages {
		if strings.Trim(r.draft.Pages[i].Path, "/") == "" {
			return &r.draft.Pages[i]
		}
	}
	if len(r.draft.Pages) > 0 {
		return &r.draft.Pages[0]
	}
	return nil
}

func (r *Renderer) renderHead(page *DraftPage) string {
	title := r.meta.SeoTitle
	if title == "" {
		title = r.meta.Name
	}
	description := r.meta.SeoDescription
	if description == "" {
		description = r.homeDescription(page)
	}
	primary := orDefault(r.meta.PrimaryColor, "#2563eb")

	var b strings.Builder
	b.WriteString("<head>\n")
	b.WriteString("<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(title))
	fmt.Fprintf(&b, "<meta name=\"description\" content=\"%s\">\n", html.EscapeString(description))
	fmt.Fprintf(&b, "<meta name=\"generator\" content=\"AI Site Builder\">\n")
	fmt.Fprintf(&b, "<meta property=\"og:type\" content=\"website\">\n")
	fmt.Fprintf(&b, "<meta property=\"og:site_name\" content=\"%s\">\n", html.EscapeString(r.meta.Name))
	fmt.Fprintf(&b, "<meta property=\"og:title\" content=\"%s\">\n", html.EscapeString(title))
	fmt.Fprintf(&b, "<meta property=\"og:description\" content=\"%s\">\n", html.EscapeString(description))
	if r.meta.FaviconKey != "" {
		fmt.Fprintf(&b, "<link rel=\"icon\" href=\"%s\">\n", html.EscapeString(r.mediaURL(r.meta.FaviconKey)))
	}
	fmt.Fprintf(&b, "<style>:root{--primary:%s}body{margin:0;font-family:system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;color:#0f172a;line-height:1.6}a{color:inherit;text-decoration:none}.container{max-width:1080px;margin:0 auto;padding:0 24px}header.site{display:flex;align-items:center;justify-content:space-between;padding:18px 0}.brand{display:flex;align-items:center;gap:10px;font-weight:700;font-size:18px}.brand img{height:34px}nav.pages{display:flex;gap:18px;font-size:14px;color:#475569}.cta{background:var(--primary);color:#fff;padding:8px 18px;border-radius:8px;font-size:14px}main section{padding:56px 0;border-top:1px solid #e2e8f0}main section:first-of-type{border-top:0}h2{font-size:26px;margin:0 0 8px}p.lead{color:#64748b;margin:0 0 28px}.grid{display:grid;gap:20px}.cols-3{grid-template-columns:repeat(3,1fr)}.cols-2{grid-template-columns:repeat(2,1fr)}.card{border:1px solid #e2e8f0;border-radius:12px;padding:20px}.card img{width:100%%;height:180px;object-fit:cover;border-radius:8px}.hero{text-align:center;padding:88px 0}.hero h1{font-size:40px;margin:0 0 16px}.hero .sub{color:#475569;font-size:17px;margin:0 0 28px}.hero .cta{display:inline-block;padding:12px 32px;font-size:15px}.faq .card{margin-bottom:12px}.stats .grid{text-align:center}.stat b{font-size:32px;color:var(--primary);display:block}.quote blockquote{margin:0;font-size:16px}.contact dl{display:grid;grid-template-columns:auto 1fr;gap:8px 16px;margin:0}footer.site{padding:28px 0;color:#94a3b8;font-size:13px;border-top:1px solid #e2e8f0;text-align:center}@media(max-width:760px){.cols-3,.cols-2{grid-template-columns:1fr}.hero h1{font-size:30px}}</style>\n", primary)
	b.WriteString(r.renderJSONLD(title, description))
	b.WriteString("</head>\n")
	return b.String()
}

func (r *Renderer) renderJSONLD(title, description string) string {
	var b strings.Builder
	b.WriteString(`<script type="application/ld+json">`)
	b.WriteString(`{"@context":"https://schema.org","@type":"WebSite",`)
	fmt.Fprintf(&b, `"name":%q,`, title)
	fmt.Fprintf(&b, `"description":%q}`, description)
	b.WriteString(`</script>\n`)
	if r.meta.LogoText != "" || r.meta.LogoImageKey != "" {
		b.WriteString(`<script type="application/ld+json">`)
		b.WriteString(`{"@context":"https://schema.org","@type":"Organization"`)
		if r.meta.LogoText != "" {
			fmt.Fprintf(&b, `,"name":%q`, r.meta.LogoText)
		}
		if r.meta.LogoImageKey != "" {
			fmt.Fprintf(&b, `,"logo":%q`, html.EscapeString(r.mediaURL(r.meta.LogoImageKey)))
		}
		b.WriteString(`}</script>\n`)
	}
	return b.String()
}

func (r *Renderer) renderHeader(current *DraftPage) string {
	var b strings.Builder
	b.WriteString("<header class=\"site\"><div class=\"container header-row\">\n")
	fmt.Fprintf(&b, "<a class=\"brand\" href=\"%s\">", html.EscapeString(pageHref(current.Path, "/")))
	if r.meta.LogoImageKey != "" {
		fmt.Fprintf(&b, "<img src=\"%s\" alt=\"%s\">", html.EscapeString(r.mediaURL(r.meta.LogoImageKey)), html.EscapeString(r.meta.LogoText))
	}
	if r.meta.LogoText != "" {
		fmt.Fprintf(&b, "<span>%s</span>", html.EscapeString(r.meta.LogoText))
	}
	b.WriteString("</a>\n")

	b.WriteString("<nav class=\"pages\" aria-label=\"站内导航\">")
	for _, page := range r.draft.Pages {
		name := orDefault(page.Name, page.Path)
		cls := ""
		if page.ID == current.ID {
			cls = " style=\"color:var(--primary);font-weight:600\""
		}
		fmt.Fprintf(&b, "<a href=\"%s\"%s>%s</a>", html.EscapeString(pageHref(current.Path, page.Path)), cls, html.EscapeString(name))
	}
	b.WriteString("</nav>\n")

	if r.meta.ContactButtonText != "" {
		b.WriteString(fmt.Sprintf("<a class=\"cta\" href=\"#contact\">%s</a>", html.EscapeString(r.meta.ContactButtonText)))
	}
	b.WriteString("</div></header>\n")
	return b.String()
}

func (r *Renderer) renderMain(page *DraftPage) string {
	var b strings.Builder
	b.WriteString("<main id=\"main\">\n")
	for i := range page.Blocks {
		block := &page.Blocks[i]
		if !block.Visible {
			continue
		}
		b.WriteString(r.renderBlock(block))
	}
	b.WriteString("</main>\n")
	return b.String()
}

func (r *Renderer) renderBlock(block *DraftBlock) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<section id=%q aria-label=%q>\n<div class=\"container\">\n", block.ID, html.EscapeString(block.Title))
	fmt.Fprintf(&b, "<h2>%s</h2>\n", html.EscapeString(block.Title))

	switch block.Type {
	case "hero":
		b.WriteString(r.renderHero(block))
	case "features", "logoWall":
		b.WriteString(r.renderLines(block))
	case "cta":
		b.WriteString(r.renderCTA(block))
	case "richText":
		b.WriteString(r.renderRichText(block))
	case "gallery":
		b.WriteString(r.renderGallery(block))
	case "video":
		b.WriteString(r.renderVideo(block))
	case "cases":
		b.WriteString(r.renderCases(block))
	case "stats":
		b.WriteString(r.renderStats(block))
	case "quote":
		b.WriteString(r.renderQuotes(block))
	case "team":
		b.WriteString(r.renderTeam(block))
	case "timeline":
		b.WriteString(r.renderTimeline(block))
	case "faq":
		b.WriteString(r.renderFAQ(block))
	case "contact":
		b.WriteString(r.renderContact(block))
	default:
		b.WriteString(r.renderLines(block))
	}

	b.WriteString("</div>\n</section>\n")
	return b.String()
}

func (r *Renderer) renderHero(block *DraftBlock) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<div class=\"hero\"><h1>%s</h1>", html.EscapeString(str(block.Content["headline"])))
	if sub := str(block.Content["subheadline"]); sub != "" {
		fmt.Fprintf(&b, "<p class=\"sub\">%s</p>", html.EscapeString(sub))
	}
	if btn := str(block.Content["button_text"]); btn != "" {
		fmt.Fprintf(&b, "<a class=\"cta\" href=\"#contact\">%s</a>", html.EscapeString(btn))
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderLines(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-3\">")
	for _, item := range items {
		fmt.Fprintf(&b, "<div class=\"card\">%s</div>", html.EscapeString(anyStr(item)))
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderCTA(block *DraftBlock) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<div class=\"hero\"><h2>%s</h2>", html.EscapeString(str(block.Content["headline"]))))
	if desc := str(block.Content["description"]); desc != "" {
		fmt.Fprintf(&b, "<p class=\"sub\">%s</p>", html.EscapeString(desc))
	}
	if btn := str(block.Content["button_text"]); btn != "" {
		fmt.Fprintf(&b, "<a class=\"cta\" href=\"#contact\">%s</a>", html.EscapeString(btn))
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderRichText(block *DraftBlock) string {
	var b strings.Builder
	if title := str(block.Content["title"]); title != "" {
		fmt.Fprintf(&b, "<h3>%s</h3>", html.EscapeString(title))
	}
	if paragraphs, ok := block.Content["paragraphs"].([]any); ok {
		for _, p := range paragraphs {
			fmt.Fprintf(&b, "<p>%s</p>", html.EscapeString(anyStr(p)))
		}
	}
	if keys, ok := block.Content["image_keys"].([]any); ok && len(keys) > 0 {
		b.WriteString("<div class=\"grid cols-2\" style=\"margin-top:16px\">")
		for _, key := range keys {
			fmt.Fprintf(&b, "<div class=\"card\"><img src=\"%s\" alt=\"%s\" loading=\"lazy\"></div>", html.EscapeString(r.mediaURL(anyStr(key))), html.EscapeString(block.Title))
		}
		b.WriteString("</div>")
	}
	return b.String()
}

func (r *Renderer) renderGallery(block *DraftBlock) string {
	images, _ := block.Content["images"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-3\">")
	for _, item := range images {
		m, _ := item.(map[string]any)
		key := str(m["image_key"])
		if key == "" {
			continue
		}
		alt := orDefault(str(m["alt"]), block.Title)
		fmt.Fprintf(&b, "<figure class=\"card\" style=\"margin:0\"><img src=\"%s\" alt=\"%s\" loading=\"lazy\">", html.EscapeString(r.mediaURL(key)), html.EscapeString(alt))
		if alt != "" {
			fmt.Fprintf(&b, "<figcaption style=\"font-size:13px;color:#64748b;margin-top:8px\">%s</figcaption>", html.EscapeString(alt))
		}
		b.WriteString("</figure>")
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderVideo(block *DraftBlock) string {
	var b strings.Builder
	b.WriteString("<div class=\"card\" style=\"padding:0;overflow:hidden\">")
	if key := str(block.Content["video_key"]); key != "" {
		poster := ""
		if cover := str(block.Content["cover_image_key"]); cover != "" {
			poster = fmt.Sprintf(" poster=\"%s\"", html.EscapeString(r.mediaURL(cover)))
		}
		fmt.Fprintf(&b, "<video src=\"%s\"%s controls playsinline style=\"width:100%%;display:block;background:#000\"></video>", html.EscapeString(r.mediaURL(key)), poster)
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderCases(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-3\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		title := str(m["title"])
		client := str(m["client"])
		desc := str(m["description"])
		b.WriteString("<article class=\"card\">")
		if key := str(m["image_key"]); key != "" {
			fmt.Fprintf(&b, "<img src=\"%s\" alt=\"%s\" loading=\"lazy\">", html.EscapeString(r.mediaURL(key)), html.EscapeString(title))
		}
		fmt.Fprintf(&b, "<h3 style=\"font-size:16px;margin:12px 0 4px\">%s</h3>", html.EscapeString(title))
		if client != "" {
			fmt.Fprintf(&b, "<div style=\"font-size:13px;color:var(--primary);margin-bottom:6px\">%s</div>", html.EscapeString(client))
		}
		if desc != "" {
			fmt.Fprintf(&b, "<p style=\"font-size:14px;color:#64748b;margin:0\">%s</p>", html.EscapeString(desc))
		}
		b.WriteString("</article>")
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderStats(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"stats\"><div class=\"grid cols-3\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		fmt.Fprintf(&b, "<div class=\"stat\"><b>%s</b><span>%s</span></div>", html.EscapeString(str(m["value"])), html.EscapeString(str(m["label"])))
	}
	b.WriteString("</div></div>")
	return b.String()
}

func (r *Renderer) renderQuotes(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-3\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		b.WriteString("<figure class=\"card quote\" style=\"margin:0\"><blockquote>")
		fmt.Fprintf(&b, "“%s”", html.EscapeString(str(m["quote"])))
		b.WriteString("</blockquote>")
		author := str(m["author"])
		company := str(m["company"])
		if author != "" || company != "" {
			fmt.Fprintf(&b, "<figcaption style=\"font-size:13px;color:#94a3b8;margin-top:10px\">%s %s</figcaption>", html.EscapeString(author), html.EscapeString(company))
		}
		b.WriteString("</figure>")
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderTeam(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-3\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		b.WriteString("<div class=\"card\">")
		fmt.Fprintf(&b, "<h3 style=\"font-size:16px;margin:0 0 2px\">%s</h3>", html.EscapeString(str(m["name"])))
		fmt.Fprintf(&b, "<div style=\"font-size:13px;color:var(--primary);margin-bottom:6px\">%s</div>", html.EscapeString(str(m["role"])))
		if desc := str(m["description"]); desc != "" {
			fmt.Fprintf(&b, "<p style=\"font-size:14px;color:#64748b;margin:0\">%s</p>", html.EscapeString(desc))
		}
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderTimeline(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"grid cols-2\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		b.WriteString("<div class=\"card\">")
		fmt.Fprintf(&b, "<div style=\"font-size:13px;font-weight:700;color:var(--primary)\">%s</div>", html.EscapeString(str(m["time"])))
		fmt.Fprintf(&b, "<h3 style=\"font-size:16px;margin:4px 0\">%s</h3>", html.EscapeString(str(m["title"])))
		if desc := str(m["description"]); desc != "" {
			fmt.Fprintf(&b, "<p style=\"font-size:14px;color:#64748b;margin:0\">%s</p>", html.EscapeString(desc))
		}
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderFAQ(block *DraftBlock) string {
	items, _ := block.Content["items"].([]any)
	var b strings.Builder
	b.WriteString("<div class=\"faq\">")
	for _, item := range items {
		m, _ := item.(map[string]any)
		fmt.Fprintf(&b, "<div class=\"card\"><h3 style=\"font-size:15px;margin:0 0 6px\">%s</h3><p style=\"margin:0;color:#64748b;font-size:14px\">%s</p></div>",
			html.EscapeString(str(m["question"])), html.EscapeString(str(m["answer"])))
	}
	b.WriteString("</div>")
	return b.String()
}

func (r *Renderer) renderContact(block *DraftBlock) string {
	var b strings.Builder
	b.WriteString("<dl>")
	if phone := str(block.Content["phone"]); phone != "" {
		fmt.Fprintf(&b, "<dt>电话</dt><dd>%s</dd>", html.EscapeString(phone))
	}
	if email := str(block.Content["email"]); email != "" {
		fmt.Fprintf(&b, "<dt>邮箱</dt><dd>%s</dd>", html.EscapeString(email))
	}
	if address := str(block.Content["address"]); address != "" {
		fmt.Fprintf(&b, "<dt>地址</dt><dd>%s</dd>", html.EscapeString(address))
	}
	b.WriteString("</dl>")
	if key := str(block.Content["qr_image_key"]); key != "" {
		fmt.Fprintf(&b, "<div style=\"margin-top:16px;text-align:center\"><img src=\"%s\" alt=\"联系二维码\" style=\"width:140px;height:140px;object-fit:contain;border:1px solid #e2e8f0;border-radius:8px;padding:6px\"></div>", html.EscapeString(r.mediaURL(key)))
	}
	return b.String()
}

func (r *Renderer) renderFooter() string {
	return fmt.Sprintf("<footer class=\"site\"><div class=\"container\">© %s · 由 AI 建站生成</div></footer>\n", html.EscapeString(r.meta.LogoText))
}

func (r *Renderer) homeDescription(page *DraftPage) string {
	for _, block := range page.Blocks {
		if block.Type == "hero" && block.Visible {
			if sub := str(block.Content["subheadline"]); sub != "" {
				return sub
			}
		}
	}
	if len(page.Blocks) > 0 {
		return page.Blocks[0].Title
	}
	return r.meta.Name
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func anyStr(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func CollectMediaKeys(draft *SiteDraft, meta *SiteMeta) []string {
	seen := make(map[string]struct{})
	add := func(key string) {
		key = strings.TrimSpace(key)
		if key != "" {
			seen[key] = struct{}{}
		}
	}
	add(meta.LogoImageKey)
	add(meta.FaviconKey)
	for _, page := range draft.Pages {
		for _, block := range page.Blocks {
			switch block.Type {
			case "richText":
				if keys, ok := block.Content["image_keys"].([]any); ok {
					for _, key := range keys {
						add(anyStr(key))
					}
				}
			case "gallery":
				if images, ok := block.Content["images"].([]any); ok {
					for _, image := range images {
						if item, ok := image.(map[string]any); ok {
							add(str(item["image_key"]))
						}
					}
				}
			case "video":
				add(str(block.Content["video_key"]))
				add(str(block.Content["cover_image_key"]))
			case "cases":
				if items, ok := block.Content["items"].([]any); ok {
					for _, item := range items {
						if value, ok := item.(map[string]any); ok {
							add(str(value["image_key"]))
						}
					}
				}
			case "contact":
				add(str(block.Content["qr_image_key"]))
			}
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	return keys
}
