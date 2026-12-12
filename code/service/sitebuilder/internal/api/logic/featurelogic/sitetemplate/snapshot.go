package sitetemplate

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"

	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type Snapshot struct {
	SchemaVersion  int                     `json:"schema_version"`
	Theme          TemplateTheme           `json:"theme"`
	Draft          render.SiteDraft        `json:"draft"`
	Instructions   string                  `json:"instructions"`
	DynamicModules sitecontent.DynamicData `json:"dynamic_modules"`
}

type TemplateTheme struct {
	PrimaryColor string `json:"primary_color"`
	Style        string `json:"style"`
}

var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)

func makeSnapshot(project models.SiteProject, instructions string) (Snapshot, error) {
	draft, err := render.ParseDraft(project.DraftData)
	if err != nil || len(draft.Pages) == 0 || len(draft.Pages) > 30 {
		return Snapshot{}, clientError("来源项目草稿不可用")
	}
	result := Snapshot{SchemaVersion: 1, Theme: TemplateTheme{PrimaryColor: "#2563eb", Style: project.VisualStyle}, Instructions: strings.TrimSpace(instructions), Draft: render.SiteDraft{SchemaVersion: 1, Pages: []render.DraftPage{}}, DynamicModules: sitecontent.DynamicData{SchemaVersion: 1, Pages: []sitecontent.DynamicPage{}}}
	if colorPattern.MatchString(project.PrimaryColor) {
		result.Theme.PrimaryColor = project.PrimaryColor
	}
	pageIDs, blockIDs, paths := map[string]string{}, map[string]string{}, map[string]bool{}
	for i, original := range draft.Pages {
		if original.Path == "" || !strings.HasPrefix(original.Path, "/") || strings.ContainsAny(original.Path, "?#\\\x00") || path.Clean(original.Path) != original.Path || paths[original.Path] {
			return Snapshot{}, clientError("来源页面路径无效")
		}
		paths[original.Path] = true
		page := render.DraftPage{ID: fmt.Sprintf("page-%d", i+1), Name: fmt.Sprintf("页面 %d", i+1), Path: original.Path, Blocks: []render.DraftBlock{}}
		if i == 0 {
			if original.Path != "/" {
				return Snapshot{}, clientError("来源项目缺少首页")
			}
			page.Name = "首页"
			page.Prompt = result.Instructions
		}
		pageIDs[original.ID] = page.ID
		if len(original.Blocks) > 100 {
			return Snapshot{}, clientError("来源页面模块过多")
		}
		for j, block := range original.Blocks {
			title, content, supported := neutralContent(block.Type)
			if !supported {
				return Snapshot{}, clientError("来源包含不支持的模板模块")
			}
			id := fmt.Sprintf("block-%d-%d", i+1, j+1)
			blockIDs[block.ID] = id
			clean := render.DraftBlock{ID: id, Type: block.Type, Title: title, Visible: block.Visible, Content: content}
			if colorPattern.MatchString(block.ThemeColor) {
				clean.ThemeColor = block.ThemeColor
			}
			page.Blocks = append(page.Blocks, clean)
		}
		result.Draft.Pages = append(result.Draft.Pages, page)
	}
	dynamic, err := sitecontent.ParseDynamic(project.DynamicData)
	if err != nil {
		return Snapshot{}, clientError("来源动态配置无效")
	}
	for _, page := range dynamic.Pages {
		id := pageIDs[page.PageID]
		if id == "" {
			continue
		}
		entry := sitecontent.DynamicPage{PageID: id, Modules: []sitecontent.Module{}}
		for i, module := range page.Modules {
			if module.Type != "carousel" && module.Type != "article_list" {
				continue
			}
			placement := sitecontent.Placement{Type: module.Placement.Type, BlockID: blockIDs[module.Placement.BlockID]}
			if placement.Type == "before_block" || placement.Type == "after_block" {
				if placement.BlockID == "" {
					continue
				}
			} else if placement.Type != "page_start" && placement.Type != "page_end" {
				continue
			}
			entry.Modules = append(entry.Modules, sitecontent.Module{ID: fmt.Sprintf("dynamic-%s-%d", id, i+1), Type: module.Type, Visible: module.Visible, Placement: placement, Config: sitecontent.ModuleConfig{PageSize: module.EffectivePageSize(), Pagination: module.Config.Pagination}})
		}
		if len(entry.Modules) > 0 {
			result.DynamicModules.Pages = append(result.DynamicModules.Pages, entry)
		}
	}
	return result, nil
}

func neutralContent(kind string) (string, map[string]any, bool) {
	switch kind {
	case "hero":
		return "首屏展示", map[string]any{"headline": "展示企业价值", "subheadline": "", "button_text": "联系我们"}, true
	case "features":
		return "核心优势", map[string]any{"items": []string{"核心优势一", "核心优势二", "核心优势三"}}, true
	case "cta":
		return "行动引导", map[string]any{"headline": "了解更多服务", "description": "", "button_text": "立即咨询"}, true
	case "richText":
		return "内容介绍", map[string]any{"title": "", "paragraphs": []string{}, "image_keys": []string{}}, true
	case "gallery":
		return "图片展示", map[string]any{"images": []any{}}, true
	case "video":
		return "视频展示", map[string]any{"video_key": "", "cover_image_key": ""}, true
	case "cases":
		return "案例展示", map[string]any{"items": []any{}}, true
	case "stats":
		return "数据展示", map[string]any{"items": []any{}}, true
	case "quote":
		return "客户评价", map[string]any{"items": []any{}}, true
	case "logoWall":
		return "合作伙伴", map[string]any{"items": []any{}}, true
	case "team":
		return "团队介绍", map[string]any{"items": []any{}}, true
	case "timeline":
		return "发展历程", map[string]any{"items": []any{}}, true
	case "faq":
		return "常见问题", map[string]any{"items": []any{}}, true
	case "contact":
		return "联系我们", map[string]any{"phone": "", "email": "", "address": "", "qr_image_key": ""}, true
	default:
		return "", nil, false
	}
}

func decodeSnapshot(raw string) (Snapshot, error) {
	var snapshot Snapshot
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return snapshot, err
	}
	if snapshot.SchemaVersion != 1 || len(snapshot.Draft.Pages) == 0 {
		return snapshot, fmt.Errorf("模板快照无效")
	}
	return snapshot, nil
}
