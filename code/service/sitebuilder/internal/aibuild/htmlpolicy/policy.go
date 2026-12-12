package htmlpolicy

import (
	"bytes"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
)

var cssURLPattern = regexp.MustCompile(`(?i)url\(\s*['"]?([^'"\s)]+)['"]?\s*\)`)

type Policy struct {
	CurrentPageID         string
	CurrentPath           string
	PagePaths             map[string]string
	PageAnchors           map[string]map[string]struct{}
	Assets                map[string]string
	PreserveManagedHeader bool
	Brand                 Branding
	Contact               Contact
	SEO                   SEOMeta
}

type SEOMeta struct {
	Title       string
	Description string
}

type Branding struct {
	HomePageID   string
	LogoText     string
	LogoAlias    string
	FaviconAlias string
}

type Contact struct {
	PageID  string
	BlockID string
	Text    string
}

func Process(document string, policy Policy) (string, error) {
	if len(document) == 0 || len(document) > 2<<20 {
		return "", fmt.Errorf("HTML 内容为空或超过上限")
	}
	if !strings.Contains(document, "<") || strings.ContainsRune(document, '\x00') {
		return "", fmt.Errorf("HTML 内容不正确")
	}
	root, err := html.Parse(strings.NewReader(document))
	if err != nil {
		return "", fmt.Errorf("解析 HTML 失败: %w", err)
	}
	hasDoctype := false
	for node := root.FirstChild; node != nil; node = node.NextSibling {
		if node.Type == html.DoctypeNode {
			hasDoctype = true
		}
	}
	if !hasDoctype {
		root.InsertBefore(&html.Node{Type: html.DoctypeNode, Data: "html"}, root.FirstChild)
	}
	header := findElement(root, "header")
	if header == nil {
		body := findElement(root, "body")
		if body == nil {
			return "", fmt.Errorf("页面缺少 body")
		}
		header = element("header", nil)
		body.InsertBefore(header, body.FirstChild)
	}
	setAttribute(header, "data-sb-header", "")
	if err := applyBranding(root, policy.Brand); err != nil {
		return "", err
	}
	if !policy.PreserveManagedHeader {
		if err := applyContact(header, policy.Contact); err != nil {
			return "", err
		}
		applyCurrentNavigation(header, policy.CurrentPageID)
	}
	injectHeaderStyle(root)
	applySEOMeta(root, policy.SEO)
	if err := validatePageAnchors(root, policy); err != nil {
		return "", err
	}
	if err := walk(root, policy); err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := html.Render(&out, root); err != nil {
		return "", err
	}
	return out.String(), nil
}

func applyBranding(root *html.Node, brand Branding) error {
	if brand.FaviconAlias != "" {
		head := findElement(root, "head")
		if head == nil {
			return fmt.Errorf("页面缺少 head，无法写入站点图标")
		}
		for _, node := range findElements(root, func(node *html.Node) bool {
			return strings.EqualFold(node.Data, "link") && relContains(node, "icon")
		}) {
			node.Parent.RemoveChild(node)
		}
		head.AppendChild(element("link", map[string]string{
			"rel":  "icon",
			"href": "asset://" + brand.FaviconAlias,
		}))
	}

	if brand.LogoAlias == "" && brand.LogoText == "" {
		return nil
	}
	if brand.HomePageID == "" {
		return fmt.Errorf("站点首页标识缺失，无法写入品牌 Logo")
	}
	header := findElement(root, "header")
	if header == nil {
		return fmt.Errorf("页面缺少 header，无法写入品牌 Logo")
	}
	slots := findElements(header, func(node *html.Node) bool {
		return hasAttribute(node, "data-sb-brand")
	})
	if len(slots) > 1 {
		return fmt.Errorf("页面品牌占位重复")
	}
	var brandLink *html.Node
	if len(slots) == 0 {
		brandLink = element("a", nil)
		header.InsertBefore(brandLink, header.FirstChild)
	} else {
		brandLink = managedLinkNode(slots[0], header)
	}
	brandLink.Data = "a"
	setAttribute(brandLink, "data-sb-brand", "")
	setAttribute(brandLink, "href", "site://"+brand.HomePageID)
	addClass(brandLink, "sb-brand")
	if brand.LogoText != "" {
		setAttribute(brandLink, "aria-label", brand.LogoText)
	} else {
		removeAttribute(brandLink, "aria-label")
	}
	clearChildren(brandLink)
	if brand.LogoAlias != "" {
		brandLink.AppendChild(element("img", map[string]string{
			"class":  "sb-brand-logo",
			"src":    "asset://" + brand.LogoAlias,
			"alt":    brand.LogoText,
			"width":  "160",
			"height": "40",
		}))
	}
	if brand.LogoText != "" {
		text := element("span", map[string]string{"class": "sb-brand-text"})
		text.AppendChild(&html.Node{Type: html.TextNode, Data: brand.LogoText})
		brandLink.AppendChild(text)
	}
	return nil
}

func findElement(root *html.Node, tag string, matches ...func(*html.Node) bool) *html.Node {
	for _, node := range findElements(root, func(node *html.Node) bool {
		if tag != "" && !strings.EqualFold(node.Data, tag) {
			return false
		}
		for _, match := range matches {
			if !match(node) {
				return false
			}
		}
		return true
	}) {
		return node
	}
	return nil
}

func findElements(root *html.Node, match func(*html.Node) bool) []*html.Node {
	var nodes []*html.Node
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.ElementNode && match(node) {
			nodes = append(nodes, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)
	return nodes
}

func element(tag string, attrs map[string]string) *html.Node {
	node := &html.Node{Type: html.ElementNode, Data: tag}
	for key, value := range attrs {
		node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
	}
	return node
}

func clearChildren(node *html.Node) {
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
}

func applySEOMeta(root *html.Node, meta SEOMeta) {
	if htmlNode := findElement(root, "html"); htmlNode != nil {
		if value, ok := getAttribute(htmlNode, "lang"); !ok || strings.TrimSpace(value) == "" {
			setAttribute(htmlNode, "lang", "zh-CN")
		}
	}
	head := findElement(root, "head")
	if head == nil {
		return
	}
	title := findElement(root, "title")
	if title == nil {
		if strings.TrimSpace(meta.Title) != "" {
			node := element("title", nil)
			node.AppendChild(&html.Node{Type: html.TextNode, Data: meta.Title})
			head.AppendChild(node)
		}
	} else if strings.TrimSpace(nodeText(title)) == "" && strings.TrimSpace(meta.Title) != "" {
		clearChildren(title)
		title.AppendChild(&html.Node{Type: html.TextNode, Data: meta.Title})
	}
	if findElement(root, "meta", func(node *html.Node) bool {
		name, ok := getAttribute(node, "name")
		return ok && strings.EqualFold(name, "description")
	}) == nil && strings.TrimSpace(meta.Description) != "" {
		head.AppendChild(element("meta", map[string]string{"name": "description", "content": meta.Description}))
	}
}

func nodeText(node *html.Node) string {
	var builder strings.Builder
	var visit func(*html.Node)
	visit = func(current *html.Node) {
		if current.Type == html.TextNode {
			builder.WriteString(current.Data)
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(node)
	return builder.String()
}

func ValidateHeadings(document string) error {
	root, err := html.Parse(strings.NewReader(document))
	if err != nil {
		return fmt.Errorf("解析 HTML 失败: %w", err)
	}
	count := len(findElements(root, func(node *html.Node) bool { return strings.EqualFold(node.Data, "h1") }))
	if count != 1 {
		return fmt.Errorf("SEO 要求全页恰好一个 h1 主标题，当前 %d 个", count)
	}
	return nil
}

func applyContact(header *html.Node, contact Contact) error {
	slots := findElements(header, func(node *html.Node) bool {
		return hasAttribute(node, "data-sb-contact")
	})
	if len(slots) > 1 {
		return fmt.Errorf("页面联系入口占位重复")
	}
	if len(slots) == 0 {
		if contact.PageID == "" || contact.BlockID == "" || strings.TrimSpace(contact.Text) == "" {
			return nil
		}
		link := element("a", map[string]string{"data-sb-contact": ""})
		header.AppendChild(link)
		slots = append(slots, link)
	}
	contactLink := managedLinkNode(slots[0], header)
	if contact.PageID == "" || contact.BlockID == "" || strings.TrimSpace(contact.Text) == "" {
		if contactLink.Parent != nil {
			contactLink.Parent.RemoveChild(contactLink)
		}
		return nil
	}
	contactLink.Data = "a"
	setAttribute(contactLink, "data-sb-contact", "")
	setAttribute(contactLink, "href", "site://"+contact.PageID+"#"+contact.BlockID)
	addClass(contactLink, "sb-contact")
	clearChildren(contactLink)
	contactLink.AppendChild(&html.Node{Type: html.TextNode, Data: contact.Text})
	return nil
}

func managedLinkNode(slot, boundary *html.Node) *html.Node {
	if strings.EqualFold(slot.Data, "a") {
		return slot
	}
	for parent := slot.Parent; parent != nil && parent != boundary; parent = parent.Parent {
		if parent.Type == html.ElementNode && strings.EqualFold(parent.Data, "a") {
			return parent
		}
	}
	return slot
}

func applyCurrentNavigation(header *html.Node, currentPageID string) {
	for _, node := range findElements(header, func(node *html.Node) bool {
		return true
	}) {
		removeClass(node, "sb-active")
		removeAttribute(node, "aria-current")
	}
	for _, node := range findElements(header, func(node *html.Node) bool {
		return strings.EqualFold(node.Data, "a")
	}) {
		if hasAttribute(node, "data-sb-brand") || hasAttribute(node, "data-sb-contact") {
			continue
		}
		href, ok := getAttribute(node, "href")
		if !ok {
			continue
		}
		pageID, blockID, err := parseSiteReference(href)
		if err == nil && blockID == "" && pageID == currentPageID {
			addClass(node, "sb-active")
			setAttribute(node, "aria-current", "page")
		}
	}
}

func injectHeaderStyle(root *html.Node) {
	head := findElement(root, "head")
	if head == nil {
		return
	}
	for _, node := range findElements(head, func(node *html.Node) bool {
		return strings.EqualFold(node.Data, "style") && hasAttribute(node, "data-sb-header-style")
	}) {
		node.Parent.RemoveChild(node)
	}
	style := element("style", map[string]string{"data-sb-header-style": ""})
	style.AppendChild(&html.Node{Type: html.TextNode, Data: `[data-sb-header],[data-sb-header] *{box-sizing:border-box}[data-sb-header]{line-height:1.2}[data-sb-header] a,[data-sb-header] button{line-height:1.2!important}[data-sb-header] .sb-brand{display:inline-flex!important;align-items:center!important;gap:10px;color:inherit;text-decoration:none;line-height:1.2;white-space:nowrap}[data-sb-header] .sb-brand-logo{display:block!important;width:160px!important;height:40px!important;max-width:220px!important;object-fit:contain!important;flex:0 0 auto}[data-sb-header] .sb-brand-text,[data-sb-header] .sb-contact{line-height:1.2}`})
	head.AppendChild(style)
}

func validatePageAnchors(root *html.Node, policy Policy) error {
	anchors := policy.PageAnchors[policy.CurrentPageID]
	for blockID := range anchors {
		matches := findElements(root, func(node *html.Node) bool {
			value, ok := getAttribute(node, "id")
			return ok && value == blockID
		})
		if len(matches) != 1 {
			return fmt.Errorf("页面模块[%s]缺少唯一锚点", blockID)
		}
	}
	return nil
}

func hasAttribute(node *html.Node, name string) bool {
	_, ok := getAttribute(node, name)
	return ok
}

func getAttribute(node *html.Node, name string) (string, bool) {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val, true
		}
	}
	return "", false
}

func setAttribute(node *html.Node, name, value string) {
	for i := range node.Attr {
		if strings.EqualFold(node.Attr[i].Key, name) {
			node.Attr[i].Key = name
			node.Attr[i].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: name, Val: value})
}

func removeAttribute(node *html.Node, name string) {
	attrs := node.Attr[:0]
	for _, attr := range node.Attr {
		if !strings.EqualFold(attr.Key, name) {
			attrs = append(attrs, attr)
		}
	}
	node.Attr = attrs
}

func addClass(node *html.Node, name string) {
	value, _ := getAttribute(node, "class")
	for _, item := range strings.Fields(value) {
		if item == name {
			return
		}
	}
	setAttribute(node, "class", strings.TrimSpace(value+" "+name))
}

func removeClass(node *html.Node, name string) {
	value, ok := getAttribute(node, "class")
	if !ok {
		return
	}
	items := strings.Fields(value)
	result := items[:0]
	for _, item := range items {
		if item != name {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		removeAttribute(node, "class")
		return
	}
	setAttribute(node, "class", strings.Join(result, " "))
}

func relContains(node *html.Node, value string) bool {
	for _, attr := range node.Attr {
		if !strings.EqualFold(attr.Key, "rel") {
			continue
		}
		for _, item := range strings.Fields(strings.ToLower(attr.Val)) {
			if item == value {
				return true
			}
		}
	}
	return false
}

func walk(node *html.Node, policy Policy) error {
	if node.Type == html.ElementNode {
		tag := strings.ToLower(node.Data)
		switch tag {
		case "script", "iframe", "object", "embed", "form", "base":
			return fmt.Errorf("不允许使用 %s 标签", tag)
		}
		for i := range node.Attr {
			attr := &node.Attr[i]
			name := strings.ToLower(attr.Key)
			if strings.HasPrefix(name, "on") {
				return fmt.Errorf("不允许事件属性 %s", name)
			}
			if name == "style" {
				value, err := rewriteCSSURLs(attr.Val, policy)
				if err != nil {
					return err
				}
				attr.Val = value
			}
			switch name {
			case "src", "poster", "href":
				value, err := rewriteURL(attr.Val, policy, name == "href")
				if err != nil {
					return err
				}
				attr.Val = value
			case "srcset":
				value, err := rewriteSrcset(attr.Val, policy)
				if err != nil {
					return err
				}
				attr.Val = value
			}
		}
		if tag == "style" && node.FirstChild != nil {
			value, err := rewriteCSSURLs(node.FirstChild.Data, policy)
			if err != nil {
				return err
			}
			node.FirstChild.Data = value
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if err := walk(child, policy); err != nil {
			return err
		}
	}
	return nil
}

func rewriteURL(value string, policy Policy, allowExternal bool) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return value, nil
	}
	if strings.HasPrefix(value, "#") {
		if !allowExternal {
			return value, nil
		}
		blockID := strings.TrimPrefix(value, "#")
		if blockID == "" || strings.Contains(blockID, "#") {
			return "", fmt.Errorf("页面锚点格式不正确")
		}
		if _, ok := policy.PageAnchors[policy.CurrentPageID][blockID]; !ok {
			return "", fmt.Errorf("引用了不存在或不可见的当前页模块")
		}
		return value, nil
	}
	if strings.HasPrefix(value, "asset://") {
		url, ok := policy.Assets[strings.TrimPrefix(value, "asset://")]
		if !ok {
			return "", fmt.Errorf("引用了未授权素材")
		}
		return url, nil
	}
	if strings.HasPrefix(value, "site://") {
		pageID, blockID, err := parseSiteReference(value)
		if err != nil {
			return "", err
		}
		path, ok := policy.PagePaths[pageID]
		if !ok {
			return "", fmt.Errorf("引用了不存在的站内页面")
		}
		if blockID != "" {
			anchors, ok := policy.PageAnchors[pageID]
			if !ok {
				return "", fmt.Errorf("引用了不存在的站内模块")
			}
			if _, ok = anchors[blockID]; !ok {
				return "", fmt.Errorf("引用了不存在或不可见的站内模块")
			}
			if pageID == policy.CurrentPageID {
				return "#" + blockID, nil
			}
		}
		href, err := staticHref(policy.CurrentPath, path)
		if err != nil {
			return "", err
		}
		if blockID != "" {
			href += "#" + blockID
		}
		return href, nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("URL 格式不正确")
	}
	if parsed.Scheme == "" && !strings.HasPrefix(value, "/") {
		return value, nil
	}
	if allowExternal && parsed.Scheme == "" && strings.HasPrefix(value, "/") && parsed.Host == "" {
		if parsed.RawQuery != "" {
			return "", fmt.Errorf("站内链接不允许查询参数")
		}
		for pageID, pagePath := range policy.PagePaths {
			if parsed.Path != pagePath {
				continue
			}
			if parsed.Fragment != "" {
				if _, ok := policy.PageAnchors[pageID][parsed.Fragment]; !ok {
					return "", fmt.Errorf("引用了不存在或不可见的站内模块")
				}
				if pageID == policy.CurrentPageID {
					return "#" + parsed.Fragment, nil
				}
			}
			href, err := staticHref(policy.CurrentPath, pagePath)
			if err != nil {
				return "", err
			}
			if parsed.Fragment != "" {
				href += "#" + parsed.Fragment
			}
			return href, nil
		}
	}
	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		if allowExternal {
			return value, nil
		}
		return "", fmt.Errorf("不允许远程媒体 URL")
	}
	if parsed.Scheme != "" || strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("不允许未授权 URL")
	}
	return value, nil
}

func parseSiteReference(value string) (string, string, error) {
	if !strings.HasPrefix(value, "site://") {
		return "", "", fmt.Errorf("站内链接格式不正确")
	}
	target := strings.TrimPrefix(value, "site://")
	if target == "" || strings.ContainsAny(target, "?\r\n\t ") || strings.Count(target, "#") > 1 {
		return "", "", fmt.Errorf("站内链接格式不正确")
	}
	parts := strings.SplitN(target, "#", 2)
	if parts[0] == "" {
		return "", "", fmt.Errorf("站内链接页面标识为空")
	}
	if len(parts) == 1 {
		return parts[0], "", nil
	}
	if parts[1] == "" {
		return "", "", fmt.Errorf("站内链接模块标识为空")
	}
	return parts[0], parts[1], nil
}

func rewriteSrcset(value string, policy Policy) (string, error) {
	parts := strings.Split(value, ",")
	for i, part := range parts {
		fields := strings.Fields(strings.TrimSpace(part))
		if len(fields) == 0 {
			continue
		}
		url, err := rewriteURL(fields[0], policy, false)
		if err != nil {
			return "", err
		}
		fields[0] = url
		parts[i] = strings.Join(fields, " ")
	}
	return strings.Join(parts, ", "), nil
}

func rewriteCSSURLs(value string, policy Policy) (string, error) {
	lower := strings.ToLower(value)
	if strings.Contains(lower, "@import") || strings.Contains(lower, "expression(") || strings.Contains(lower, "javascript:") {
		return "", fmt.Errorf("CSS 包含不允许的语法")
	}
	var rewriteErr error
	value = cssURLPattern.ReplaceAllStringFunc(value, func(match string) string {
		if rewriteErr != nil {
			return match
		}
		parts := cssURLPattern.FindStringSubmatch(match)
		url, err := rewriteURL(parts[1], policy, false)
		if err != nil {
			rewriteErr = err
			return match
		}
		return "url(" + url + ")"
	})
	return value, rewriteErr
}

func staticHref(currentPath, targetPath string) (string, error) {
	currentStorage, err := render.PageStoragePath(currentPath)
	if err != nil {
		return "", err
	}
	targetStorage, err := render.PageStoragePath(targetPath)
	if err != nil {
		return "", err
	}
	href, err := filepath.Rel(filepath.Dir(currentStorage), targetStorage)
	if err != nil {
		return "", err
	}
	return href, nil
}
