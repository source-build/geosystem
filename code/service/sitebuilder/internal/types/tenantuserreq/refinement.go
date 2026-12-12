package tenantuserreq

import "sourcebuild.cn/code/microservices/internal/types"

type ListRefinementSessionsRequest struct {
	types.PageRequest
}

type CreateRefinementSessionRequest struct {
	ProjectID uint `json:"project_id" validate:"required,gt=0"`
}

type CreateRefinementTurnRequest struct {
	IdempotencyKey string `json:"idempotency_key" validate:"required,max=128"`
	Prompt         string `json:"prompt" validate:"required,max=4000"`
}
