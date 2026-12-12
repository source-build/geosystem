package remotecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/online/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/online/internal/conn"
)

type Signal struct {
	SessionID string          `json:"session_id,omitempty"`
	Type      string          `json:"type"`
	SDP       string          `json:"sdp,omitempty"`
	Candidate json.RawMessage `json:"candidate,omitempty"`
	Reason    string          `json:"reason,omitempty"`
}

func validateSignal(signal Signal, fromDevice bool) error {
	switch signal.Type {
	case "offer":
		if fromDevice {
			return errors.New("非法信令方向")
		}
		if len(signal.SDP) == 0 || len(signal.SDP) > 65536 || !strings.HasPrefix(signal.SDP, "v=0") {
			return errors.New("SDP无效")
		}
	case "answer":
		if !fromDevice {
			return errors.New("非法信令方向")
		}
		if len(signal.SDP) == 0 || len(signal.SDP) > 65536 || !strings.HasPrefix(signal.SDP, "v=0") {
			return errors.New("SDP无效")
		}
	case "ice":
		if len(signal.Candidate) == 0 || len(signal.Candidate) > 8192 {
			return errors.New("ICE无效")
		}
		if string(signal.Candidate) == "null" {
			return nil
		}
		var candidate struct {
			Candidate        string  `json:"candidate"`
			SDPMid           *string `json:"sdpMid"`
			SDPMLineIndex    *uint16 `json:"sdpMLineIndex"`
			UsernameFragment *string `json:"usernameFragment"`
		}
		if json.Unmarshal(signal.Candidate, &candidate) != nil || len(candidate.Candidate) > 4096 || candidate.Candidate == "" || (candidate.SDPMid != nil && len(*candidate.SDPMid) > 256) || (candidate.UsernameFragment != nil && len(*candidate.UsernameFragment) > 256) {
			return errors.New("ICE格式无效")
		}
	case "accepted":
		if !fromDevice {
			return errors.New("非法信令方向")
		}
	case "close":
		if len(signal.Reason) > 256 {
			return errors.New("关闭原因过长")
		}
	default:
		return errors.New("不支持的远控信令")
	}
	return nil
}

func (m *Manager) publish(ctx context.Context, signal Signal) {
	raw, err := json.Marshal(signal)
	if err != nil {
		return
	}
	_ = fit.RDB.Publish(ctx, rediskeys.RemoteSignalChannel(), string(raw)).Err()
}

func (m *Manager) DeviceSignal(cn *conn.Connection, signal Signal) {
	if m == nil || len(signal.SDP) > 65536 || validateSignal(signal, true) != nil || !ValidID(signal.SessionID) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	session, _, err := m.load(ctx, signal.SessionID)
	if err != nil || session.DeviceCode != cn.OwnerID || session.ConnectionID != cn.ConnectionID {
		return
	}
	if !m.allowRate(ctx, "device:"+session.ID, 300) {
		m.End(ctx, session, "远控信令过于频繁")
		return
	}
	if signal.Type == "close" {
		reason := "设备已结束远控"
		if signal.Reason != "" {
			reason = "desktop: " + strings.Map(func(r rune) rune {
				if r < 32 || r == 127 {
					return -1
				}
				return r
			}, signal.Reason)
		}
		m.End(ctx, session, reason)
		return
	}
	m.publish(ctx, signal)
}

func (m *Manager) subscribe() {
	for m.ctx.Err() == nil {
		sub := m.Svc.Redis.Subscribe(m.ctx, rediskeys.RemoteSignalChannel(), rediskeys.RemoteDeviceChannel())
		if _, err := sub.Receive(m.ctx); err != nil {
			_ = sub.Close()
			select {
			case <-m.ctx.Done():
				return
			case <-time.After(time.Second):
				continue
			}
		}
		m.ready.Store(true)
		messages := sub.Channel()
	loop:
		for {
			select {
			case <-m.ctx.Done():
				break loop
			case message, ok := <-messages:
				if !ok {
					break loop
				}
				if len(message.Payload) > 98304 {
					continue
				}
				if message.Channel == rediskeys.RemoteDeviceChannel() {
					var request deviceMessage
					if json.Unmarshal([]byte(message.Payload), &request) == nil {
						if found, delivered := deliverDevice(request); found && !delivered && request.Action != "remote_stop" {
							var target struct {
								SessionID string `json:"session_id"`
							}
							if json.Unmarshal(request.Data, &target) == nil && ValidID(target.SessionID) {
								m.publish(m.ctx, Signal{SessionID: target.SessionID, Type: "close", Reason: "设备信令拥塞或连接已变化"})
							}
						}
					}
					continue
				}
				var signal Signal
				if json.Unmarshal([]byte(message.Payload), &signal) != nil || !ValidID(signal.SessionID) {
					continue
				}
				m.mu.Lock()
				client := m.controllers[signal.SessionID]
				m.mu.Unlock()
				if client != nil {
					client.deliver(signal)
				}
			}
		}
		m.ready.Store(false)
		_ = sub.Close()
		m.mu.Lock()
		for _, client := range m.controllers {
			client.close()
		}
		m.mu.Unlock()
	}
}

func (m *Manager) Close() {
	m.cancel()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, client := range m.controllers {
		client.close()
	}
}
