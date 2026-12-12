package sitecontent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const EmptyDynamicData = `{"schema_version":1,"pages":[]}`
const MaxDynamicBytes = 256 << 10
const MaxModulesPerPage = 20
const MaxPageSize = 50

var moduleIDPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,99}$`)

type DynamicData struct {
	SchemaVersion int           `json:"schema_version"`
	Pages         []DynamicPage `json:"pages"`
}

type DynamicPage struct {
	PageID  string   `json:"page_id"`
	Modules []Module `json:"modules"`
}

type Module struct {
	ID        string       `json:"id"`
	Type      string       `json:"type"`
	Visible   bool         `json:"visible"`
	Prompt    string       `json:"prompt"`
	Placement Placement    `json:"placement"`
	Config    ModuleConfig `json:"config"`
}

type Placement struct {
	Type    string `json:"type"`
	BlockID string `json:"block_id,omitempty"`
}

type ModuleConfig struct {
	CarouselGroupID uint `json:"carousel_group_id,omitempty"`
	CategoryID      uint `json:"category_id,omitempty"`
	PageSize        int  `json:"page_size,omitempty"`
	Pagination      bool `json:"pagination,omitempty"`
}

type Page struct {
	ID     string  `json:"id"`
	Blocks []Block `json:"blocks"`
}

type Block struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
}

func ParseDynamic(raw string) (DynamicData, error) {
	data := DynamicData{SchemaVersion: 1, Pages: []DynamicPage{}}
	if raw == "" || raw == "{}" {
		return data, nil
	}
	if len(raw) > MaxDynamicBytes {
		return data, fmt.Errorf("动态配置超过大小限制")
	}
	if strings.TrimSpace(raw) == "null" {
		return data, fmt.Errorf("动态配置不能为null，请使用空pages清空")
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return data, fmt.Errorf("动态配置格式错误: %w", err)
	}
	if data.SchemaVersion != 1 {
		return data, fmt.Errorf("不支持的动态配置版本")
	}
	if data.Pages == nil {
		data.Pages = []DynamicPage{}
	}
	return data, nil
}

func ValidateDynamic(data DynamicData, pages []Page) error {
	if data.SchemaVersion != 1 && (data.SchemaVersion != 0 || len(data.Pages) != 0) {
		return fmt.Errorf("不支持的动态配置版本")
	}
	if len(data.Pages) > 30 {
		return fmt.Errorf("动态页面数量超过限制")
	}
	pageIndex := make(map[string]map[string]bool, len(pages))
	staticIDs := map[string]bool{}
	for _, page := range pages {
		blocks := map[string]bool{}
		for _, block := range page.Blocks {
			blocks[block.ID] = block.Visible
			staticIDs[block.ID] = true
		}
		pageIndex[page.ID] = blocks
	}
	seenPages := map[string]bool{}
	seenModules := map[string]bool{}
	for _, page := range data.Pages {
		blocks, exists := pageIndex[page.PageID]
		if !exists || seenPages[page.PageID] {
			return fmt.Errorf("动态配置页面不存在或重复")
		}
		seenPages[page.PageID] = true
		if len(page.Modules) > MaxModulesPerPage {
			return fmt.Errorf("页面%s动态模块数量超过限制", page.PageID)
		}
		for _, module := range page.Modules {
			if !moduleIDPattern.MatchString(module.ID) || seenModules[module.ID] || staticIDs[module.ID] {
				return fmt.Errorf("动态模块ID无效、重复或与静态模块冲突")
			}
			seenModules[module.ID] = true
			if len(module.Prompt) > 8000 {
				return fmt.Errorf("动态模块提示词超过限制")
			}
			switch module.Type {
			case "carousel":
				if module.Config.CarouselGroupID == 0 || module.Config.CategoryID != 0 {
					return fmt.Errorf("轮播模块必须绑定轮播组")
				}
			case "article_list":
				if module.Config.CategoryID == 0 || module.Config.CarouselGroupID != 0 {
					return fmt.Errorf("文章列表必须绑定文章分类")
				}
			default:
				return fmt.Errorf("不支持的动态模块类型")
			}
			if module.Type == "article_list" && (module.Config.PageSize < 0 || module.Config.PageSize > MaxPageSize) {
				return fmt.Errorf("动态模块分页大小无效")
			}
			switch module.Placement.Type {
			case "page_start", "page_end":
				if module.Placement.BlockID != "" {
					return fmt.Errorf("页面级定位不能指定静态模块")
				}
			case "before_block", "after_block":
				if !blocks[module.Placement.BlockID] {
					return fmt.Errorf("动态模块%s的定位模块不存在或已隐藏，请重新定位", module.ID)
				}
			default:
				return fmt.Errorf("动态模块定位类型无效")
			}
		}
	}
	return nil
}

func (d DynamicData) ModulesForPage(pageID string) []Module {
	for _, page := range d.Pages {
		if page.PageID == pageID {
			return page.Modules
		}
	}
	return nil
}

func (d DynamicData) FindModule(id string) (Module, bool) {
	for _, page := range d.Pages {
		for _, module := range page.Modules {
			if module.ID == id && module.Visible {
				return module, true
			}
		}
	}
	return Module{}, false
}

func (m Module) EffectivePageSize() int {
	if m.Config.PageSize <= 0 {
		return 6
	}
	if m.Config.PageSize > MaxPageSize {
		return MaxPageSize
	}
	return m.Config.PageSize
}

func ScriptStoragePath(pageID string) string {
	sum := sha256.Sum256([]byte(pageID))
	return "scripts/" + hex.EncodeToString(sum[:]) + ".js"
}
