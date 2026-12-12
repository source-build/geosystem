// Package knowledgemodules 定义企业知识库的图文模块和向现有创作字段的投影。
package knowledgemodules

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxModules = 150 // 每个知识库最多子模块数。
	maxImages  = 30  // 每个知识库最多图片数。
)

// Section 标识图文子模块所属的一级条目。
type Section struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

// Module 按知识库编辑顺序存储的图文子模块。
type Module struct {
	ID      string   `json:"id"`                // 在当前知识库中稳定且唯一的模块标识。
	Type    string   `json:"type"`              // 业务类型，与显示标题独立。
	Title   string   `json:"title"`             // Tab 显示标题。
	Content string   `json:"content"`           // 纯文本素材，可留空。
	Images  []Image  `json:"images"`            // 有序的云空间图片引用。
	Section *Section `json:"section,omitempty"` // 缺省时为既有平铺图文模块。
}

// Image 将文件引用、替代文本和详情预览地址保存在同一个对象中。
type Image struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// UnmarshalJSON 读取当前图片列表，也兼容既有的图片键和图片名称字段。
func (m *Module) UnmarshalJSON(data []byte) error {
	type moduleFields Module
	var decoded struct {
		moduleFields
		ImageKeys  []string          `json:"image_keys"`
		ImageNames map[string]string `json:"image_names"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if decoded.Images == nil {
		decoded.Images = make([]Image, 0, len(decoded.ImageKeys))
		for _, key := range decoded.ImageKeys {
			decoded.Images = append(decoded.Images, Image{Key: key, Name: decoded.ImageNames[key]})
		}
	}
	*m = Module(decoded.moduleFields)
	return nil
}

var moduleID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

var fieldByType = map[string]string{
	"brand": "brand_intro", "product": "product_service", "features": "product_features",
	"story": "brand_story", "pain_points": "user_pain_points", "trust": "trust_endorsement",
	"case": "customer_cases", "faq": "faq", "directions": "creation_directions",
	"copywriting": "copywriting_types", "custom": "other_info",
}

// Decode 读取模块；数据库的 NULL 表示旧版，非 NULL 的空数组表示尚无模块的新版。
func Decode(raw *string) ([]Module, error) {
	if raw == nil {
		return []Module{}, nil
	}
	var modules []Module
	if err := json.Unmarshal([]byte(*raw), &modules); err != nil {
		return nil, fmt.Errorf("解析知识库模块: %w", err)
	}
	if modules == nil {
		return nil, fmt.Errorf("知识库模块必须保存为数组")
	}
	return modules, nil
}

// Normalize 校验模块数量、标识、类型、分组和图片，保持编辑器的排列顺序。
func Normalize(input []Module) ([]Module, error) {
	if len(input) > MaxModules {
		return nil, fmt.Errorf("每个知识库最多添加 %d 个子模块", MaxModules)
	}
	out := make([]Module, 0, len(input))
	ids := make(map[string]struct{}, len(input))
	sections := make(map[string]Section)
	type sectionTitleKey struct {
		sectionID string
		title     string
	}
	titles := make(map[sectionTitleKey]struct{}, len(input))
	imageCount := 0
	for i, m := range input {
		if !moduleID.MatchString(m.ID) {
			return nil, fmt.Errorf("第 %d 个模块标识无效", i+1)
		}
		if _, exists := ids[m.ID]; exists {
			return nil, fmt.Errorf("第 %d 个模块的标识重复", i+1)
		}
		ids[m.ID] = struct{}{}
		if _, ok := fieldByType[m.Type]; !ok {
			return nil, fmt.Errorf("第 %d 个模块的类型无效", i+1)
		}
		m.Title = strings.TrimSpace(m.Title)
		m.Content = strings.TrimSpace(m.Content)
		if m.Title == "" || utf8.RuneCountInString(m.Title) > 64 {
			return nil, fmt.Errorf("第 %d 个模块的标题须为 1 到 64 个字符", i+1)
		}
		if m.Section != nil {
			section := *m.Section
			section.Title = strings.TrimSpace(section.Title)
			if !moduleID.MatchString(section.ID) || section.Title == "" || utf8.RuneCountInString(section.Title) > 64 {
				return nil, fmt.Errorf("第 %d 个子模块的所属条目标识或名称无效", i+1)
			}
			switch section.Kind {
			case "company", "brand":
				if section.ID != section.Kind {
					return nil, fmt.Errorf("第 %d 个子模块的企业或品牌条目标识无效", i+1)
				}
			case "product", "case", "custom":
				if section.ID == "company" || section.ID == "brand" {
					return nil, fmt.Errorf("第 %d 个子模块使用了保留的条目标识", i+1)
				}
			default:
				return nil, fmt.Errorf("第 %d 个子模块的所属条目类型无效", i+1)
			}
			if previous, exists := sections[section.ID]; exists && previous != section {
				return nil, fmt.Errorf("第 %d 个子模块的所属条目信息不一致", i+1)
			}
			sections[section.ID] = section
			titleKey := sectionTitleKey{sectionID: section.ID, title: strings.ToLower(m.Title)}
			if _, exists := titles[titleKey]; exists {
				return nil, fmt.Errorf("资料模块「%s」的子模块标题「%s」重复", section.Title, m.Title)
			}
			titles[titleKey] = struct{}{}
			m.Section = &section
		}
		imageCount += len(m.Images)
		if imageCount > maxImages {
			return nil, fmt.Errorf("每个知识库最多添加 %d 张图片", maxImages)
		}
		images := make([]Image, 0, len(m.Images))
		seen := make(map[string]struct{}, len(m.Images))
		for _, image := range m.Images {
			key := strings.TrimSpace(image.Key)
			if key == "" || len(key) > 1024 {
				return nil, fmt.Errorf("第 %d 个模块有无效的图片引用", i+1)
			}
			if _, exists := seen[key]; exists {
				return nil, fmt.Errorf("第 %d 个模块的图片不能重复", i+1)
			}
			seen[key] = struct{}{}
			name := strings.TrimSpace(image.Name)
			if utf8.RuneCountInString(name) > 128 {
				return nil, fmt.Errorf("第 %d 个模块的图片替代文本不能超过 128 个字符", i+1)
			}
			images = append(images, Image{Key: key, Name: name})
		}
		m.Images = images
		out = append(out, m)
	}
	return out, nil
}

// Project 仅投影传入的模块。选择品牌模块时才注入基础栏中的公司、品牌信息。
func Project(modules []Module, companyName, brandName string) map[string]string {
	fields := make(map[string]string)
	for _, m := range modules {
		content := strings.TrimSpace(m.Content)
		if content == "" {
			continue
		}
		if m.Type == "brand" {
			fields["company_name"], fields["brand_name"] = companyName, brandName
		}
		field := fieldByType[m.Type]
		if field == "" {
			continue
		}
		if m.Type == "custom" {
			content = m.Title + "\n" + content
		}
		if before := fields[field]; before != "" {
			content = before + "\n\n" + content
		}
		fields[field] = content
	}
	return fields
}
