package knowledgemodules

import "strings"

// NormalizeWritingOptions 保留偏好的选择顺序，移除重复值和空值；空选择返回空数组。
func NormalizeWritingOptions(input []string) []string {
	options := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, value := range input {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			options = append(options, value)
		}
	}
	return options
}

// WritingOptions 解析原有知识库列保存的偏好，不改变已有数据格式。
func WritingOptions(stored string) []string {
	return NormalizeWritingOptions(strings.Split(stored, ","))
}

// EffectiveWritingOptions 未传覆盖项时使用知识库默认值；显式空数组不回退到默认值。
func EffectiveWritingOptions(override []string, stored string) []string {
	if override == nil {
		return WritingOptions(stored)
	}
	return NormalizeWritingOptions(override)
}
