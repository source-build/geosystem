package conn

import "fmt"

func (s *Server) AddDeviceConnection(deviceCode string, cn *Connection) {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()

	if old, exists := s.deviceConnections[deviceCode]; exists {
		old.Close(false)
	}

	s.deviceConnections[deviceCode] = cn
}

func (s *Server) RemoveDeviceConnection(deviceCode string, cn *Connection) {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()

	if s.deviceConnections[deviceCode] == cn {
		delete(s.deviceConnections, deviceCode)
	}
}

func (s *Server) SendToDevice(deviceCode string, action MessageAction, data interface{}) error {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()

	cn, exists := s.deviceConnections[deviceCode]
	if !exists || !cn.IsActive() {
		return fmt.Errorf("设备 %s 不在线", deviceCode)
	}

	cn.SendData(EventMessage, action, data)

	return nil
}

func (s *Server) OnlineDevices() map[string]*Connection {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()

	result := make(map[string]*Connection, len(s.deviceConnections))
	for code, cn := range s.deviceConnections {
		result[code] = cn
	}
	return result
}

func (s *Server) IsOnlineBatch(deviceCodes []string) map[string]*Connection {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()

	result := make(map[string]*Connection, len(deviceCodes))
	for _, code := range deviceCodes {
		if cn, ok := s.deviceConnections[code]; ok {
			result[code] = cn
		}
	}
	return result
}
