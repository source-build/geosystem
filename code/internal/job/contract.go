package job

import (
	"context"
	"fmt"
	"os"
)

const (
	EventTypeConfigChanged = "config_changed"
	EventTypeRunNow        = "run_now"
)

type Callback func(ctx context.Context) error

type SnapshotLoader func(ctx context.Context) (Snapshot, error)

type TaskConfig struct {
	ID       uint   `json:"id"`
	JobCode  string `json:"job_code"`
	JobName  string `json:"job_name"`
	CronSpec string `json:"cron_spec"`
	Enabled  bool   `json:"enabled"`
	Version  uint64 `json:"version"`
}

type Snapshot struct {
	SchemaVersion int          `json:"schema_version"`
	Revision      int64        `json:"revision"`
	ServiceCode   string       `json:"service_code"`
	Tasks         []TaskConfig `json:"tasks"`
}

type Event struct {
	SchemaVersion int    `json:"schema_version"`
	Type          string `json:"type"`
	ExecutionID   string `json:"execution_id,omitempty"`
	Revision      int64  `json:"revision,omitempty"`
	ServiceCode   string `json:"service_code"`
	JobID         uint   `json:"job_id,omitempty"`
	JobCode       string `json:"job_code,omitempty"`
	RequestedBy   uint   `json:"requested_by,omitempty"`
	RequestedAt   string `json:"requested_at,omitempty"`
}

func ServiceEventPrefix(namespace, serviceCode string) string {
	return fmt.Sprintf("/%s/scheduler/v1/services/%s/", namespace, serviceCode)
}

func ServiceSnapshotKey(namespace, serviceCode string) string {
	return ServiceEventPrefix(namespace, serviceCode) + "config"
}

func ServiceRunNowPrefix(namespace, serviceCode string) string {
	return ServiceEventPrefix(namespace, serviceCode) + "executions/"
}

func ServiceRunNowKey(namespace, serviceCode, eventID string) string {
	return ServiceRunNowPrefix(namespace, serviceCode) + eventID
}

func CurrentNamespace() string {
	return os.Getenv("NAMESPACE")
}
