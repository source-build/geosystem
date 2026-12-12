package tenantmemberreq

import "sourcebuild.cn/code/microservices/internal/types"

type PublishSmartPublishTaskItemRequest struct {
	ArticleID      uint   `json:"article_id" validate:"required"`
	MediaID        uint   `json:"media_id" validate:"required"`
	PublishURL     string `json:"publish_url" validate:"required"`
	PublishAccount string `json:"publish_account" validate:"omitempty"`
}

type QuerySmartPublishTaskItemListRequest struct {
	types.PageRequest
}
