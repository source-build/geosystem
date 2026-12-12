package conn

import "encoding/json"

type MessageEventType string

type MessageAction string

const (
	EventConnect MessageEventType = "connect"

	EventHeartbeat MessageEventType = "heartbeat"

	EventMessage MessageEventType = "message"

	EventClose MessageEventType = "close"

	EventError MessageEventType = "error"
)

const (
	ActionGetAIWindowCount          MessageAction = "get_ai_window_count"
	ActionGetWindowList             MessageAction = "get_window_list"
	ActionCreateWindow              MessageAction = "create_window"
	ActionGetWindowDetail           MessageAction = "get_window_detail"
	ActionSetWindowProxy            MessageAction = "set_window_proxy"
	ActionSetWindowSpecialDiagnosis MessageAction = "set_window_special_diagnosis"
	ActionRestartWindow             MessageAction = "restart_window"
	ActionDeleteWindow              MessageAction = "delete_window"
	ActionGetWindowData             MessageAction = "get_window_data"
	ActionRestartApp                MessageAction = "restart_app"
)

type Message struct {
	Event  MessageEventType `json:"event"`
	Action MessageAction    `json:"action"`
	Data   interface{}      `json:"data"`
	ID     string           `json:"id"`
}

func (m *Message) Marshal() string {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(jsonData)
}

type MessageSender interface {
	Send(data []byte) error
	Close() error
}

type ConnectionOptions struct {
	ConnectionID string
	OwnerID      string
	DeviceType   string
	Protocol     string
	InstanceID   string
	IP           string
}

type ClientMessage struct {
	Action    string          `json:"action"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId,omitempty"`
}

type MessageHandler func(cn *Connection, data json.RawMessage)
