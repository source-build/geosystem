package conn

import (
	"fmt"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

type userConnSet struct {
	connections map[string]*Connection
}

func (s *Server) AddUserConnection(userID string, deviceType string, cn *Connection) {
	s.userMutex.Lock()
	defer s.userMutex.Unlock()

	set, exists := s.userConnections[userID]
	if !exists {
		set = &userConnSet{
			connections: make(map[string]*Connection),
		}
		s.userConnections[userID] = set
	}

	if old, exists := set.connections[deviceType]; exists {
		old.Close(false)
	}

	set.connections[deviceType] = cn
}

func (s *Server) RemoveUserConnection(userID string, deviceType string, cn *Connection) {
	s.userMutex.Lock()
	defer s.userMutex.Unlock()

	set, exists := s.userConnections[userID]
	if !exists {
		return
	}

	if set.connections[deviceType] != cn {
		return
	}

	delete(set.connections, deviceType)

	if len(set.connections) == 0 {
		delete(s.userConnections, userID)
	}
}

func (s *Server) SendToUser(userID string, action MessageAction, data interface{}) error {
	s.userMutex.RLock()
	defer s.userMutex.RUnlock()

	set, exists := s.userConnections[userID]
	if !exists {
		return fmt.Errorf("用户 %s 不在线", userID)
	}

	sentCount := 0
	for deviceType, cn := range set.connections {
		if cn.IsActive() {
			cn.SendData(EventMessage, action, data)
		} else {
			flog.Info("用户设备连接已过期", zap.String("userID", userID), zap.String("deviceType", deviceType))
		}
	}

	if sentCount == 0 {
		return fmt.Errorf("用户 %s 没有活跃连接", userID)
	}

	return nil
}

func (s *Server) SendToUserDevice(userID string, deviceType string, action MessageAction, data interface{}) error {
	s.userMutex.RLock()
	defer s.userMutex.RUnlock()

	set, exists := s.userConnections[userID]
	if !exists {
		return fmt.Errorf("用户 %s 不在线", userID)
	}

	cn, exists := set.connections[deviceType]
	if !exists || !cn.IsActive() {
		return fmt.Errorf("用户 %s 的 %s 设备不在线", userID, deviceType)
	}

	cn.SendData(EventMessage, action, data)
	return nil
}
