package adminreq

import "sourcebuild.cn/code/microservices/internal/types"

type ListRefinementReviewRequest struct {
	types.PageRequest
	Scope string `form:"scope" validate:"omitempty,oneof=pending history"`
}

type ReviewRefinementCallRequest struct {
	Action           string `json:"action" validate:"required,oneof=refund consume"`
	PromptTokens     int64  `json:"prompt_tokens"`
	CompletionTokens int64  `json:"completion_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
	Note             string `json:"note" validate:"max=500"`
}
