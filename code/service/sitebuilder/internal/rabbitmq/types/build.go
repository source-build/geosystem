package types

import "encoding/json"

type BuildRequestedMessage struct {
	BuildID   uint   `json:"build_id"`
	ProjectID uint   `json:"project_id"`
	TenantID  string `json:"tenant_id"`
	UserID    uint   `json:"user_id"`
}

func (m BuildRequestedMessage) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

func (m *BuildRequestedMessage) Unmarshal(data []byte) error {
	return json.Unmarshal(data, m)
}
