package sse

import (
	"context"
	"sync"
)

var (
	server *Server
	once   sync.Once
)

func GetServer() *Server {
	if server == nil {
		once.Do(func() {
			NewSSEServer()
		})
	}

	return server
}

func NewSSEServer() {
	server = NewServer(context.Background())

	go server.Start()
}
