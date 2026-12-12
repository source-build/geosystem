package specialdiagnosis

import "sourcebuild.cn/code/microservices/internal/types"

type KeywordListRequest struct {
	types.PageRequest
	MainKeyword string `form:"main_keyword" validate:"omitempty,max=128"`
	Source      string `form:"source" validate:"omitempty,oneof=keyword topic"`
	OwnOnly     bool   `form:"own_only"`
	OwnerID     uint   `form:"owner_id"`
	KeywordID   uint   `form:"keyword_id"`
	Content     string `form:"content" validate:"omitempty,max=255"`
}
