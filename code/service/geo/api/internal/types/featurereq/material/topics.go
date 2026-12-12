package material

import "sourcebuild.cn/code/microservices/internal/types"

type CreateTopicRequest struct {
	KeywordId uint   `json:"keyword_id" validate:"required"`
	Content   string `json:"content" validate:"required,max=255"`
}

type EditTopicRequest struct {
	Content      string `json:"content" validate:"omitempty,max=255"`
	Status       *int   `json:"status" validate:"omitempty,oneof=0 1"`
	RecordStatus *int   `json:"record_status" validate:"omitempty,oneof=0 1"`
}

type QueryTopicListRequest struct {
	types.PageRequest
	KeywordId    *uint  `form:"keyword_id" json:"keyword_id"`
	Content      string `form:"content" json:"content" validate:"omitempty,max=255"`
	Status       *int   `form:"status" json:"status" validate:"omitempty,oneof=0 1"`
	RecordStatus *int   `form:"record_status" json:"record_status" validate:"omitempty,oneof=0 1"`
}

type QueryTopicOptionsRequest struct {
	types.PageRequest
	KeywordId uint   `form:"keyword_id" json:"keyword_id" validate:"required"`
	Keyword   string `form:"keyword" json:"keyword" validate:"omitempty,max=255"`
}

type TopicByIdsRequest struct {
	Ids []uint `form:"ids" json:"ids" validate:"required,min=1"`
}
