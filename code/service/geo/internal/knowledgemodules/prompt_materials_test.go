package knowledgemodules

import (
	"testing"
)

func TestFormatPromptMaterialsPreservesGroups(t *testing.T) {
	modules := []Module{
		{Type: "product", Title: "规格", Content: "甲规格", Section: &Section{ID: "a", Title: "产品一"}},
		{Type: "product", Title: "规格", Content: "乙规格", Section: &Section{ID: "b", Title: "产品二"}},
		{Type: "product", Title: "产品特点", Content: "甲特点", Section: &Section{ID: "a", Title: "产品一"}},
		{Type: "case", Title: "无正文", Images: []Image{{Key: "private-file.jpg", URL: "https://example.com/file.jpg"}}},
		{Type: "copywriting", Title: "偏好", Content: "不应出现在资料段落"},
	}
	got := FormatPromptMaterials(modules, "未选公司", "未选品牌")
	want := "### 产品一\n\n#### 规格\n> 甲规格\n\n#### 产品特点\n> 甲特点\n\n### 产品二\n\n#### 规格\n> 乙规格"
	if got != want {
		t.Fatalf("expected grouped selected text only, got %q", got)
	}
}

func TestFormatPromptWritingPreferencesOmitsEmptyFields(t *testing.T) {
	if got := FormatPromptWritingPreferences(" ", "问答式"); got != "- 文案风格：问答式" {
		t.Fatalf("expected only selected style, got %q", got)
	}
	if got := FormatPromptWritingPreferences("", " "); got != "" {
		t.Fatalf("expected no preference section, got %q", got)
	}
}
