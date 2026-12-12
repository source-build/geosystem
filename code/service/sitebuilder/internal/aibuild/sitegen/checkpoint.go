package sitegen

import (
	"context"
	"time"
)

const (
	PlanCheckpointID = "__plan__"
	MaxModelCalls    = 3
	MaxResponseBytes = 3 << 20
	ModelCallTimeout = 60 * time.Minute
	PageTimeout      = MaxModelCalls*ModelCallTimeout + 2*time.Minute
)

func BuildTimeout(pageCount int) time.Duration {
	return time.Duration(max(pageCount, 1)+1)*PageTimeout + 10*time.Minute
}

type Checkpoint struct {
	PageID          string         `json:"page_id"`
	Path            string         `json:"path"`
	State           string         `json:"state"`
	InputHash       string         `json:"input_hash"`
	PlanHash        string         `json:"plan_hash"`
	ContractVersion string         `json:"contract_version"`
	RawResponse     string         `json:"raw_response"`
	FinishReason    string         `json:"finish_reason"`
	ResponseSaved   bool           `json:"response_saved"`
	Candidate       *GeneratedPage `json:"candidate,omitempty"`
	Plan            *SitePlan      `json:"plan,omitempty"`
	Calls           int            `json:"calls"`
	Tokens          int            `json:"tokens"`
	RepairAttempts  int            `json:"repair_attempts"`
	UsageUnknown    int            `json:"usage_unknown"`
	LastError       string         `json:"last_error"`
	StartedAt       time.Time      `json:"started_at"`
	DeadlineAt      time.Time      `json:"deadline_at"`
}

type Repository interface {
	Load(ctx context.Context, pageID string) (*Checkpoint, error)
	Save(ctx context.Context, checkpoint *Checkpoint) error
	BeginCall(ctx context.Context, pageID string) (*Checkpoint, error)
}

type ModelBinding struct {
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
}

type Options struct {
	Repository Repository
	Model      *ModelBinding
}
