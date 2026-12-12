package sse

import "github.com/go-jose/go-jose/v4/json"

type UserConnectCacheType struct {
	Sid string `json:"sid"`
	Dt  string `json:"dt,omitempty"`
}

func (u *UserConnectCacheType) Marshal() string {
	j, _ := json.Marshal(u)
	return string(j)
}

type MessageEventType string

const (
	EventConnect MessageEventType = "connect"

	EventHeartbeat MessageEventType = "heartbeat"

	EventMessage MessageEventType = "message"

	EventClose MessageEventType = "close"
)
