package knowledgemodules

import (
	"strings"
	"testing"
)

func TestDecodeReturnsEmptyModuleArray(t *testing.T) {
	missing, err := Decode(nil)
	if err != nil || missing == nil || len(missing) != 0 {
		t.Fatalf("missing modules should return an empty array: %v, %v", missing, err)
	}
	raw := "[]"
	empty, err := Decode(&raw)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("an empty new knowledge base must be an array: %v, %v", empty, err)
	}
}

func TestProjectDoesNotAddUnselectedBrandFacts(t *testing.T) {
	chosen := []Module{{Type: "case", Title: "新客户", Content: "交付于十二月"}, {Type: "custom", Title: "备注", Content: "可展示"}}
	facts := Project(chosen, "未选公司", "未选品牌")
	if facts["customer_cases"] != "交付于十二月" || facts["other_info"] != "备注\n可展示" {
		t.Fatalf("selected facts were lost: %#v", facts)
	}
	for _, field := range []string{"company_name", "brand_name", "product_service"} {
		if _, present := facts[field]; present {
			t.Errorf("unexpected unselected field %s", field)
		}
	}
	facts = Project(append(chosen, Module{Type: "brand", Content: "品牌历史"}), "公司", "品牌")
	if facts["company_name"] != "公司" || facts["brand_name"] != "品牌" || facts["brand_intro"] != "品牌历史" {
		t.Fatalf("selected brand module must project its business fields: %#v", facts)
	}
}

func TestNormalizeAllowsDraftAndRejectsMalformedModules(t *testing.T) {
	module := Module{ID: "module-1", Title: " 案例 ", Type: "case"}
	got, err := Normalize([]Module{module})
	if err != nil || got[0].Title != "案例" || got[0].Content != "" || got[0].Images == nil {
		t.Fatalf("empty drafts are valid and should normalize to arrays: %#v, %v", got, err)
	}
	if _, err := Normalize([]Module{module, module}); err == nil {
		t.Fatal("repeated module IDs must be rejected")
	}
	module.Content = strings.Repeat("字", 4001)
	if _, err := Normalize([]Module{module}); err != nil {
		t.Fatalf("long module text should be accepted: %v", err)
	}
}
