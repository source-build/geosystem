package remotecontrol

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type controller struct {
	ws     *websocket.Conn
	events chan Signal
	done   chan struct{}
	once   sync.Once
}

func (c *controller) close() { c.once.Do(func() { close(c.done); _ = c.ws.Close() }) }
func (c *controller) deliver(signal Signal) {
	select {
	case <-c.done:
		return
	default:
	}
	select {
	case c.events <- signal:
	case <-c.done:
	default:
		c.close()
	}
}
func (c *controller) write(value any) error {
	if err := c.ws.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	return c.ws.WriteJSON(value)
}

var unauthenticated atomic.Int32

func (m *Manager) Connect(c *gin.Context) {
	if m.Svc.Redis == nil || !m.ready.Load() || !AllowedOrigin(c.GetHeader("Origin")) {
		c.Status(http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	allowed := m.allowRate(ctx, "connect:"+c.ClientIP(), 20)
	cancel()
	if !allowed {
		c.Status(http.StatusTooManyRequests)
		return
	}
	if unauthenticated.Add(1) > 64 {
		unauthenticated.Add(-1)
		c.Status(http.StatusTooManyRequests)
		return
	}
	pending := true
	defer func() {
		if pending {
			unauthenticated.Add(-1)
		}
	}()
	upgrader := websocket.Upgrader{ReadBufferSize: 4096, WriteBufferSize: 4096, HandshakeTimeout: 5 * time.Second, CheckOrigin: func(r *http.Request) bool { return AllowedOrigin(r.Header.Get("Origin")) }}
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(2048)
	if ws.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return
	}
	var auth struct {
		Type   string `json:"type"`
		Ticket string `json:"ticket"`
	}
	if ws.ReadJSON(&auth) != nil || auth.Type != "authenticate" {
		return
	}
	ctx, cancel = context.WithTimeout(c.Request.Context(), 8*time.Second)
	session, raw, err := m.authenticate(ctx, auth.Ticket, c.GetHeader("Origin"))
	cancel()
	if err != nil {
		return
	}
	unauthenticated.Add(-1)
	pending = false
	client := &controller{ws: ws, events: make(chan Signal, 64), done: make(chan struct{})}
	defer client.close()
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cleanupCancel()
		m.End(cleanupCtx, session, "远控连接已结束")
	}()
	m.mu.Lock()
	if len(m.controllers) >= 128 || m.controllers[session.ID] != nil {
		m.mu.Unlock()
		return
	}
	m.controllers[session.ID] = client
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		if m.controllers[session.ID] == client {
			delete(m.controllers, session.ID)
		}
		m.mu.Unlock()
	}()
	if client.write(map[string]any{"type": "ready", "session_id": session.ID, "expires_at": session.ExpiresAt, "ice_servers": session.ICEServers}) != nil {
		return
	}
	ws.SetReadLimit(98304)
	if ws.SetReadDeadline(time.Now().Add(20*time.Second)) != nil {
		return
	}
	input := make(chan Signal, 64)
	go func() {
		defer client.close()
		for {
			var signal Signal
			if ws.ReadJSON(&signal) != nil {
				return
			}
			if signal.SessionID != "" && signal.SessionID != session.ID {
				return
			}
			if signal.Type != "ping" && validateSignal(signal, false) != nil {
				return
			}
			if ws.SetReadDeadline(time.Now().Add(20*time.Second)) != nil {
				return
			}
			select {
			case input <- signal:
			case <-client.done:
				return
			default:
				return
			}
		}
	}()
	ctx, cancel = context.WithTimeout(m.ctx, 8*time.Second)
	err = m.touch(ctx, session, raw)
	cancel()
	if err != nil {
		return
	}
	select {
	case <-client.done:
		return
	case event := <-client.events:
		if event.Type == "close" {
			return
		}
	default:
	}
	start := map[string]any{"session_id": session.ID, "scope": "application", "expires_at": session.ExpiresAt, "lease_until": leaseUntil(session), "ice_servers": session.ICEServers, "operator_id": session.Identity.UserID}
	if m.sendDevice(session, "remote_start", start) != nil {
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	deviceReady := false
	offered := false
	answered := false
	deadline := time.Now().Add(45 * time.Second)
	lastPing := time.Now()
	windowStart := time.Now()
	messageCount := 0
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-client.done:
			return
		case signal := <-input:
			if time.Since(windowStart) > time.Minute {
				windowStart = time.Now()
				messageCount = 0
			}
			messageCount++
			if messageCount > 300 {
				return
			}
			if signal.Type == "ping" {
				lastPing = time.Now()
				if client.write(map[string]string{"type": "pong"}) != nil {
					return
				}
				continue
			}
			if signal.Type == "close" {
				return
			}
			if !deviceReady {
				return
			}
			if signal.Type == "offer" {
				if offered {
					return
				}
				offered = true
			}
			if signal.Type == "ice" && !offered {
				return
			}
			signal.SessionID = session.ID
			if m.sendDevice(session, "remote_signal", signal) != nil {
				return
			}
		case signal := <-client.events:
			if signal.Type == "close" {
				_ = client.write(map[string]string{"type": "close", "reason": signal.Reason})
				return
			}
			if signal.Type == "accepted" {
				if deviceReady {
					return
				}
				deviceReady = true
				deadline = time.Now().Add(30 * time.Second)
			}
			if signal.Type == "answer" {
				if !deviceReady || !offered || answered {
					return
				}
				answered = true
			}
			if signal.Type == "ice" && !deviceReady {
				return
			}
			if client.write(signal) != nil {
				return
			}
		case <-ticker.C:
			if !answered && time.Now().After(deadline) {
				reason := "desktop 准备应用窗口超时，未返回设备就绪信号"
				if deviceReady {
					reason = "WebRTC 协商超时，未收到 desktop 的媒体应答"
				}
				_ = client.write(map[string]string{"type": "close", "reason": reason})
				return
			}
			if time.Since(lastPing) > 15*time.Second {
				_ = client.write(map[string]string{"type": "close", "reason": "浏览器远控心跳超时"})
				return
			}
			ctx, cancel := context.WithTimeout(m.ctx, 8*time.Second)
			err := m.touch(ctx, session, raw)
			cancel()
			if err != nil {
				_ = client.write(map[string]string{"type": "close", "reason": "远控授权、设备状态或租约已失效"})
				return
			}
			if m.sendDevice(session, "remote_lease", map[string]any{"session_id": session.ID, "lease_until": leaseUntil(session)}) != nil {
				return
			}
		}
	}
}

func leaseUntil(session *Session) int64 {
	until := time.Now().Add(15 * time.Second).UnixMilli()
	if until > session.ExpiresAt {
		return session.ExpiresAt
	}
	return until
}
