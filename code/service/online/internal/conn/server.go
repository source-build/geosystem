package conn

import (
	"sync"
)

var (
	server *Server
	once   sync.Once
)

type Server struct {
	deviceConnections map[string]*Connection
	deviceMutex       sync.RWMutex

	userConnections map[string]*userConnSet
	userMutex       sync.RWMutex
}

func NewServer() *Server {
	return &Server{
		deviceConnections: make(map[string]*Connection),
		userConnections:   make(map[string]*userConnSet),
	}
}

func GetServer() *Server {
	if server == nil {
		once.Do(func() {
			server = NewServer()
		})
	}

	return server
}

func (s *Server) Shutdown() []string {
	s.deviceMutex.Lock()
	deviceCodes := make([]string, 0, len(s.deviceConnections))
	for code, cn := range s.deviceConnections {
		deviceCodes = append(deviceCodes, code)
		cn.Close(false)
	}
	s.deviceConnections = make(map[string]*Connection)
	s.deviceMutex.Unlock()

	s.userMutex.Lock()
	for _, conns := range s.userConnections {
		for _, cn := range conns.connections {
			cn.Close(false)
		}
	}
	s.userConnections = make(map[string]*userConnSet)
	s.userMutex.Unlock()

	return deviceCodes
}
