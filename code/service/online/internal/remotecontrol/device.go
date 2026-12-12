package remotecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/online/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/online/internal/conn"
)

type deviceMessage struct {
	DeviceCode   string          `json:"device_code"`
	ConnectionID string          `json:"connection_id"`
	Action       string          `json:"action"`
	Data         json.RawMessage `json:"data"`
}

func deliverDevice(message deviceMessage) (bool, bool) {
	switch message.Action {
	case "remote_start", "remote_signal", "remote_lease", "remote_stop":
	default:
		return false, false
	}
	connections := conn.GetServer().IsOnlineBatch([]string{message.DeviceCode})
	cn := connections[message.DeviceCode]
	if cn == nil || cn.ConnectionID != message.ConnectionID {
		return false, false
	}
	if !cn.IsActive() {
		return true, false
	}
	return true, cn.TrySendData(conn.EventMessage, conn.MessageAction(message.Action), message.Data)
}

func (m *Manager) sendDevice(s *Session, action string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	message := deviceMessage{DeviceCode: s.DeviceCode, ConnectionID: s.ConnectionID, Action: action, Data: raw}
	if found, delivered := deliverDevice(message); found {
		if delivered {
			return nil
		}
		return errors.New("远控设备信令拥塞或连接已变化")
	}
	raw, err = json.Marshal(message)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return fit.RDB.Publish(ctx, rediskeys.RemoteDeviceChannel(), string(raw)).Err()
}

const releaseConnectionScript = `
local raw=redis.call('HGET',KEYS[1],ARGV[1])
if not raw then return 0 end
local ok,value=pcall(cjson.decode,raw)
if not ok or value.connId~=ARGV[2] then return 0 end
redis.call('HDEL',KEYS[1],ARGV[1])
return 1`

func (m *Manager) ReleaseDeviceConnection(ctx context.Context, code, id string) bool {
	if m == nil || m.Svc.Redis == nil {
		return false
	}
	result, err := m.Svc.Redis.Eval(ctx, releaseConnectionScript, []string{rediskeys.DeviceConnectionsKey()}, code, id).Int()
	return err == nil && result == 1
}
