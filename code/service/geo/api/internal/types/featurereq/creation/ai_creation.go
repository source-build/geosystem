package creation

import "sourcebuild.cn/code/microservices/internal/types"

type QueryCreationTaskListRequest struct {
	types.PageRequest
	Name      string `form:"name" json:"name" validate:"omitempty,max=32"`
	Status    *int   `form:"status" json:"status" validate:"omitempty,max=32"`
	StartTime string `form:"start_time" json:"start_time" validate:"omitempty,datetime=2006-01-02"`
	EndTime   string `form:"end_time" json:"end_time" validate:"omitempty,datetime=2006-01-02"`
}

type CreateAICreationTaskRequest struct {
	Name           string `json:"name" validate:"required,max=32"`
	ArticleClassID uint   `json:"article_class_id" validate:"omitempty,min=0"`
	KeywordID      uint   `json:"keyword_id" validate:"required"`

	TopicsIds []uint `json:"topics_ids" validate:"omitempty,max=50,dive,required,min=1"`

	// 图库ID
	ImageLibraryID uint `json:"image_library_id" validate:"omitempty,min=0"`
	// 文章配图数量（当 image_library_id 存在时必填且需 >0）
	ImageCount         int      `json:"image_count" validate:"omitempty,gt=0"`
	KnowledgeBaseID    uint     `json:"knowledge_base_id" validate:"required,min=0"`                               // 企业知识库 ID。
	KnowledgeModuleIDs []string `json:"knowledge_module_ids" validate:"required,min=1,dive,required"`              // 从该知识库选中的非空文本模块 ID，按请求顺序保存。
	CreationDirections []string `json:"creation_directions" validate:"omitempty,max=20,dive,max=20,excludes=0x2C"` // 本次创作方向；不传沿用知识库默认值，空数组清空。
	CopywritingTypes   []string `json:"copywriting_types" validate:"omitempty,max=10,dive,max=30,excludes=0x2C"`   // 本次文案类型；不传沿用知识库默认值，空数组清空。
	// 内容创作指令
	ContentInstruction int `json:"content_instruction" validate:"omitempty,min=0"`
	// 标题创作指令
	TitleInstruction int `json:"title_instruction" validate:"omitempty,min=0"`
	// 创作数量
	Count int `json:"count" validate:"required,min=1"`
}
