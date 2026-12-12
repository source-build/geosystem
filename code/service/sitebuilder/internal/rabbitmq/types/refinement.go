package types

import "encoding/json"

type RefinementTurnMessage struct {
	SessionID uint   `json:"session_id"`
	TurnID    uint   `json:"turn_id"`
	TenantID  string `json:"tenant_id"`
	UserID    uint   `json:"user_id"`
}

func (m RefinementTurnMessage) Marshal() ([]byte, error)     { return json.Marshal(m) }
func (m *RefinementTurnMessage) Unmarshal(data []byte) error { return json.Unmarshal(data, m) }
