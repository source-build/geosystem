package material

import (
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
	"sourcebuild.cn/code/microservices/internal/types"
)

// CreateKnowledgeBaseRequest 新增企业知识库请求。
type CreateKnowledgeBaseRequest struct {
	Name               string                     `json:"name" validate:"required,max=64"`                                           // 知识库名称。
	CompanyName        string                     `json:"company_name" validate:"max=100"`                                           // 公司全称。
	BrandName          string                     `json:"brand_name" validate:"max=100"`                                             // 品牌简称。
	BrandKeywords      []string                   `json:"brand_keywords" validate:"max=8,dive,max=30"`                               // 品牌命中词。
	CreationDirections []string                   `json:"creation_directions" validate:"omitempty,max=20,dive,max=20,excludes=0x2C"` // 创作方向，选填；编辑时空数组清空。
	CopywritingTypes   []string                   `json:"copywriting_types" validate:"omitempty,max=10,dive,max=30,excludes=0x2C"`   // 文案类型，选填；编辑时空数组清空。
	Modules            *[]knowledgemodules.Module `json:"modules"`                                                                   // 必须传入模块数组；空数组允许创建尚未录入内容的知识库。
}

// EditKnowledgeBaseRequest 编辑模块化企业知识库，未传的字段不修改。
type EditKnowledgeBaseRequest struct {
	Name               string                     `json:"name" validate:"omitempty,max=64"`                                          // 知识库名称，空字符串不修改。
	CompanyName        *string                    `json:"company_name" validate:"omitempty,max=100"`                                 // 公司全称，空字符串可清空。
	BrandName          *string                    `json:"brand_name" validate:"omitempty,max=100"`                                   // 品牌简称，空字符串可清空。
	BrandKeywords      []string                   `json:"brand_keywords" validate:"omitempty,max=8,dive,max=30"`                     // 品牌命中词，空数组可清空。
	CreationDirections []string                   `json:"creation_directions" validate:"omitempty,max=20,dive,max=20,excludes=0x2C"` // 创作方向，选填；编辑时空数组清空。
	CopywritingTypes   []string                   `json:"copywriting_types" validate:"omitempty,max=10,dive,max=30,excludes=0x2C"`   // 文案类型，选填；编辑时空数组清空。
	Modules            *[]knowledgemodules.Module `json:"modules"`                                                                   // 模块的完整列表及顺序；空数组表示移除所有模块。
}

// QueryKnowledgeBaseListRequest 查询企业知识库列表请求。
type QueryKnowledgeBaseListRequest struct {
	types.PageRequest        // 分页参数。
	Keyword           string `form:"keyword" json:"keyword" validate:"omitempty,max=100"` // 匹配知识库名称、品牌简称、公司全称或品牌命中词。
}
