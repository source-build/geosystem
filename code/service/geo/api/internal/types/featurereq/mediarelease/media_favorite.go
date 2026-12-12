package mediarelease

import "sourcebuild.cn/code/microservices/internal/types"

type CreateMediaFavoriteGroupRequest struct {
	Name string `json:"name" validate:"required,max=50"`
}

type EditMediaFavoriteGroupRequest struct {
	Name string `json:"name" validate:"required,max=50"`
}

type CreateMediaFavoriteRequest struct {
	MediaID   uint   `json:"media_id" validate:"required"`
	GroupID   uint   `json:"group_id" validate:"omitempty"`
	GroupName string `json:"group_name" validate:"omitempty,max=50"`
}

type QueryMediaFavoriteListRequest struct {
	types.PageRequest
	GroupID uint   `form:"group_id" json:"group_id" validate:"omitempty"`
	Name    string `form:"name" json:"name" validate:"omitempty,max=100"`
}
