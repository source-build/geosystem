package sitegen

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/cityprofile"
)

const (
	PromptVersion       = "sitegen-v6"
	MaxPages            = 30
	MaxHTMLBytes        = 2 << 20
	MaxKnowledgeBytes   = 32 << 10
	MaxInstructionsSize = 8 << 10
	MaxRepairAttempts   = 1
)

type CityContext struct {
	RootProjectID uint                 `json:"root_project_id"`
	CityCode      int64                `json:"city_code"`
	CityName      string               `json:"city_name"`
	CitySlug      string               `json:"city_slug"`
	Profile       *cityprofile.Profile `json:"profile,omitempty"`
	LocalFacts    string               `json:"local_facts,omitempty"`
}

type BuildInput struct {
	ProjectID             uint                    `json:"project_id"`
	TenantID              string                  `json:"tenant_id"`
	CreatorUserID         uint                    `json:"creator_user_id"`
	Meta                  render.SiteMeta         `json:"meta"`
	Draft                 render.SiteDraft        `json:"draft"`
	Dynamic               sitecontent.DynamicData `json:"dynamic_data"`
	City                  *CityContext            `json:"city,omitempty"`
	RequestedInstructions string                  `json:"requested_instructions"`
}

type KnowledgeSnapshot struct {
	KnowledgeBaseID  uint   `json:"knowledge_base_id,omitempty"`
	Name             string `json:"name,omitempty"`
	CompanyName      string `json:"company_name,omitempty"`
	BrandName        string `json:"brand_name,omitempty"`
	BrandKeywords    string `json:"brand_keywords,omitempty"`
	ProductService   string `json:"product_service,omitempty"`
	ProductFeatures  string `json:"product_features,omitempty"`
	BrandStory       string `json:"brand_story,omitempty"`
	UserPainPoints   string `json:"user_pain_points,omitempty"`
	TrustEndorsement string `json:"trust_endorsement,omitempty"`
	CustomerCases    string `json:"customer_cases,omitempty"`
	OtherInfo        string `json:"other_info,omitempty"`
}

type MediaAsset struct {
	Alias     string `json:"alias"`
	SourceKey string `json:"-"`
	URL       string `json:"-"`
}

type SiteBrand struct {
	HomePageID   string `json:"home_page_id"`
	LogoText     string `json:"logo_text,omitempty"`
	LogoAlias    string `json:"logo_alias,omitempty"`
	FaviconAlias string `json:"favicon_alias,omitempty"`
}

type MediaManifest struct {
	Assets []MediaAsset `json:"assets"`
	Brand  SiteBrand    `json:"brand"`
}

type SitePlan struct {
	Positioning     string     `json:"positioning"`
	Audience        string     `json:"audience"`
	ConversionGoal  string     `json:"conversion_goal"`
	BrandVoice      string     `json:"brand_voice"`
	VisualDirection string     `json:"visual_direction"`
	Navigation      string     `json:"navigation"`
	HeaderHTML      string     `json:"header_html"`
	FooterHTML      string     `json:"footer_html"`
	Pages           []PagePlan `json:"pages"`
}

type PagePlan struct {
	PageID         string `json:"page_id"`
	Path           string `json:"path"`
	Goal           string `json:"goal"`
	SEOFocus       string `json:"seo_focus"`
	SeoTitle       string `json:"seo_title"`
	SeoDescription string `json:"seo_description"`
	ContentPlan    string `json:"content_plan"`
}

type GeneratedPage struct {
	PageID     string `json:"page_id"`
	Path       string `json:"path"`
	HTML       string `json:"html"`
	Javascript string `json:"javascript"`
}

type AIMetadata struct {
	PromptVersion  string `json:"prompt_version"`
	Provider       string `json:"provider,omitempty"`
	Model          string `json:"model,omitempty"`
	PlanTokens     int    `json:"plan_tokens,omitempty"`
	PageTokens     int    `json:"page_tokens,omitempty"`
	RepairAttempts int    `json:"repair_attempts,omitempty"`
	ModelCalls     int    `json:"model_calls,omitempty"`
	UsageUnknown   int    `json:"usage_unknown,omitempty"`
}

func ValidateBuildInput(input BuildInput) error {
	if input.ProjectID == 0 || input.TenantID == "" || input.CreatorUserID == 0 {
		return fmt.Errorf("构建项目身份信息缺失")
	}
	if len(input.Draft.Pages) == 0 {
		return fmt.Errorf("站点草稿缺少页面")
	}
	if len(input.Draft.Pages) > MaxPages {
		return fmt.Errorf("站点页面数超过上限")
	}
	if len(input.RequestedInstructions) > MaxInstructionsSize {
		return fmt.Errorf("生成要求超过上限")
	}
	if input.City != nil {
		if input.City.RootProjectID == 0 || input.City.CityCode <= 0 || strings.TrimSpace(input.City.CityName) == "" || len(input.City.LocalFacts) > 8000 {
			return fmt.Errorf("城市分站资料不合法")
		}
		if input.City.Profile != nil {
			if err := cityprofile.Validate(*input.City.Profile); err != nil {
				return err
			}
		}
	}

	ids := make(map[string]struct{}, len(input.Draft.Pages))
	paths := make(map[string]struct{}, len(input.Draft.Pages))
	for _, page := range input.Draft.Pages {
		if strings.TrimSpace(page.ID) == "" || page.ID == PlanCheckpointID || strings.TrimSpace(page.Name) == "" {
			return fmt.Errorf("站点页面标识或名称为空")
		}
		if strings.ContainsAny(page.ID, "#?") || strings.IndexFunc(page.ID, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}) >= 0 {
			return fmt.Errorf("站点页面标识格式不正确")
		}
		if _, ok := ids[page.ID]; ok {
			return fmt.Errorf("站点页面标识重复")
		}
		ids[page.ID] = struct{}{}
		reservedPath := strings.ToLower(strings.TrimSuffix(page.Path, "/"))
		if reservedPath == "/_site" || strings.HasPrefix(reservedPath, "/_site/") || reservedPath == "/articles" || strings.HasPrefix(reservedPath, "/articles/") || reservedPath == "/sitemap.xml" {
			return fmt.Errorf("页面路径使用站点内容服务保留前缀")
		}
		storagePath, err := render.PageStoragePath(page.Path)
		if err != nil {
			return err
		}
		if _, ok := paths[storagePath]; ok {
			return fmt.Errorf("站点页面路径重复")
		}
		paths[storagePath] = struct{}{}

		blockIDs := make(map[string]struct{}, len(page.Blocks))
		for _, block := range page.Blocks {
			blockID := strings.TrimSpace(block.ID)
			if blockID == "" {
				return fmt.Errorf("页面[%s]模块标识为空", page.Name)
			}
			if strings.ContainsAny(block.ID, "#?") || strings.IndexFunc(block.ID, func(r rune) bool {
				return unicode.IsSpace(r) || unicode.IsControl(r)
			}) >= 0 {
				return fmt.Errorf("页面[%s]模块标识格式不正确", page.Name)
			}
			if _, ok := blockIDs[blockID]; ok {
				return fmt.Errorf("页面[%s]模块标识重复", page.Name)
			}
			blockIDs[blockID] = struct{}{}
		}
	}
	return sitecontent.ValidateDynamic(input.Dynamic, DynamicPages(input.Draft))
}

func DynamicPages(draft render.SiteDraft) []sitecontent.Page {
	pages := make([]sitecontent.Page, 0, len(draft.Pages))
	for _, p := range draft.Pages {
		page := sitecontent.Page{ID: p.ID, Blocks: make([]sitecontent.Block, 0, len(p.Blocks))}
		for _, b := range p.Blocks {
			page.Blocks = append(page.Blocks, sitecontent.Block{ID: b.ID, Visible: b.Visible})
		}
		pages = append(pages, page)
	}
	return pages
}

func ValidateSitePlan(plan SitePlan, draft render.SiteDraft) error {
	if strings.TrimSpace(plan.Positioning) == "" || len(plan.Pages) != len(draft.Pages) {
		return fmt.Errorf("全站规划页面不完整")
	}
	if !strings.Contains(strings.ToLower(plan.HeaderHTML), "<header") || !strings.Contains(strings.ToLower(plan.FooterHTML), "<footer") {
		return fmt.Errorf("全站规划缺少统一页头页脚")
	}
	if err := validateHeaderContract(plan.HeaderHTML, draft); err != nil {
		return err
	}
	pages := make(map[string]string, len(draft.Pages))
	for _, page := range draft.Pages {
		pages[page.ID] = page.Path
	}
	seen := make(map[string]struct{}, len(plan.Pages))
	for _, pagePlan := range plan.Pages {
		path, ok := pages[pagePlan.PageID]
		if !ok || path != pagePlan.Path {
			return fmt.Errorf("全站规划包含非既有页面")
		}
		if _, ok := seen[pagePlan.PageID]; ok {
			return fmt.Errorf("全站规划页面重复")
		}
		seen[pagePlan.PageID] = struct{}{}
	}
	return nil
}

func validateHeaderContract(headerHTML string, draft render.SiteDraft) error {
	root, err := html.Parse(strings.NewReader("<!doctype html><html><body>" + headerHTML + "</body></html>"))
	if err != nil {
		return fmt.Errorf("解析统一页头失败: %w", err)
	}

	brandCount := 0
	contactCount := 0
	pageLinks := make(map[string]struct{}, len(draft.Pages))
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.ElementNode {
			if hasHTMLAttribute(node, "data-sb-brand") {
				brandCount++
			}
			if hasHTMLAttribute(node, "data-sb-contact") {
				contactCount++
			}
			if strings.EqualFold(node.Data, "a") {
				if href, ok := getHTMLAttribute(node, "href"); ok && strings.HasPrefix(href, "site://") && !strings.Contains(href, "#") {
					pageLinks[strings.TrimPrefix(href, "site://")] = struct{}{}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)

	if brandCount != 1 {
		return fmt.Errorf("统一页头必须包含唯一品牌占位")
	}
	for _, page := range draft.Pages {
		if _, ok := pageLinks[page.ID]; !ok {
			return fmt.Errorf("统一页头导航未覆盖页面[%s]", page.Name)
		}
	}

	hasContact := false
	for _, page := range draft.Pages {
		for _, block := range page.Blocks {
			if block.Visible && strings.EqualFold(block.Type, "contact") {
				hasContact = true
				break
			}
		}
		if hasContact {
			break
		}
	}
	if hasContact && contactCount != 1 {
		return fmt.Errorf("统一页头必须包含唯一联系入口占位")
	}
	if !hasContact && contactCount > 1 {
		return fmt.Errorf("统一页头联系入口占位重复")
	}
	return nil
}

func hasHTMLAttribute(node *html.Node, name string) bool {
	_, ok := getHTMLAttribute(node, name)
	return ok
}

func getHTMLAttribute(node *html.Node, name string) (string, bool) {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val, true
		}
	}
	return "", false
}
