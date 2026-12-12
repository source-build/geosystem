package knowledgemodules

import (
	"strings"
)

type promptMaterialGroup struct {
	title string   // 提示词中显示的一级资料组名称。
	parts []string // 按选材顺序排列的子模块正文及适用的基础信息。
}

var promptGroupLabels = map[string]string{
	"brand": "品牌介绍", "product": "产品与服务", "features": "产品与服务",
	"story": "品牌故事", "pain_points": "用户痛点", "trust": "信任背书",
	"case": "客户案例", "faq": "常见问答", "custom": "自定义资料",
}

// FormatPromptMaterials 保留已选资料的一级分组和二级标题，不按固定业务字段合并正文。
// 已确认的公共图片地址跟随所属子模块；不把额外图库插图或写法偏好混入企业素材。
func FormatPromptMaterials(modules []Module, companyName, brandName string) string {
	var groups []promptMaterialGroup
	indexes := make(map[string]int, len(modules))
	identityAdded := false
	for _, module := range modules {
		body := strings.TrimSpace(module.Content)
		if body == "" || module.Type == "directions" || module.Type == "copywriting" {
			continue
		}
		key, title := "type:"+module.Type, promptGroupLabels[module.Type]
		if module.Section != nil {
			key, title = "section:"+module.Section.ID, module.Section.Title
		}
		title = promptHeading(title, "其他资料")
		i, ok := indexes[key]
		if !ok {
			i = len(groups)
			indexes[key] = i
			groups = append(groups, promptMaterialGroup{title: title})
		}
		group := &groups[i]
		if !identityAdded && (module.Type == "brand" || (module.Section != nil && module.Section.Kind == "brand")) {
			var identity []string
			if company := strings.TrimSpace(companyName); company != "" {
				identity = append(identity, "公司全称："+company)
			}
			if brand := strings.TrimSpace(brandName); brand != "" {
				identity = append(identity, "品牌简称："+brand)
			}
			if len(identity) != 0 {
				group.parts = append(group.parts, "#### 品牌基础信息\n"+quotePromptMaterial(strings.Join(identity, "\n")))
			}
			identityAdded = true
		}
		heading := promptHeading(module.Title, "资料正文")
		part := "#### " + heading + "\n" + quotePromptMaterial(body)
		var images []string
		for _, image := range module.Images {
			if image.URL != "" {
				images = append(images, "- "+promptHeading(image.Name, heading)+"："+image.URL)
			}
		}
		if len(images) != 0 {
			part += "\n\n本子模块的知识库图片：\n" + strings.Join(images, "\n")
		}
		group.parts = append(group.parts, part)
	}
	sections := make([]string, 0, len(groups))
	for _, group := range groups {
		sections = append(sections, "### "+group.title+"\n\n"+strings.Join(group.parts, "\n\n"))
	}
	return strings.Join(sections, "\n\n")
}

// FormatPromptWritingPreferences 只输出有值的创作偏好，显式清空后不会产生空标签。
func FormatPromptWritingPreferences(directions, copywritingTypes string) string {
	var lines []string
	if directions = strings.TrimSpace(directions); directions != "" {
		lines = append(lines, "- 创作方向："+directions)
	}
	if copywritingTypes = strings.TrimSpace(copywritingTypes); copywritingTypes != "" {
		lines = append(lines, "- 文案风格："+copywritingTypes)
	}
	return strings.Join(lines, "\n")
}

func promptHeading(title, fallback string) string {
	if cleaned := strings.Join(strings.Fields(title), " "); cleaned != "" {
		return cleaned
	}
	return fallback
}

func quotePromptMaterial(text string) string {
	return "> " + strings.ReplaceAll(text, "\n", "\n> ")
}
