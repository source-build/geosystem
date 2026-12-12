package sse

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/env"
)

type Connection struct {
	ConnectionID string `json:"connectionId"`
	UserID       string `json:"userId"`
	DeviceType   string `json:"deviceType"`
	InstanceID   string `json:"instanceId"`
	IP           string `json:"ip"`
	CacheKey     string `json:"cacheKey"`

	ConnectedAt time.Time `json:"connectedAt"`
	LastActive  time.Time `json:"lastActive"`

	C      *gin.Context
	Ctx    context.Context
	Cancel context.CancelFunc

	mutex  sync.RWMutex
	Closed bool
}

type Message struct {
	Event MessageEventType `json:"event"`
	Data  interface{}      `json:"data"`
	ID    string           `json:"id"`
	Retry int              `json:"retry"`
}

func (m *Message) Marshal() string {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(jsonData)
}

type ConnectionOptions struct {
	ConnectionID string `json:"connectionId"`
	UserID       string `json:"userId"`
	DeviceType   string `json:"deviceType"`
	InstanceID   string `json:"instanceId"`
	IP           string `json:"ip"`
	CacheKey     string `json:"cacheKey"`
}

func NewConnection(options ConnectionOptions) *Connection {
	ctx, cancel := context.WithCancel(context.Background())
	conn := &Connection{
		ConnectionID: options.ConnectionID,
		UserID:       options.UserID,
		DeviceType:   options.DeviceType,
		InstanceID:   options.InstanceID,
		IP:           options.IP,
		CacheKey:     options.CacheKey,

		LastActive:  time.Now(),
		ConnectedAt: time.Now(),

		Ctx:    ctx,
		Cancel: cancel,

		Closed: false,
	}

	go conn.keepAlive()

	return conn
}

func (c *Connection) keepAlive() {
	ticker := time.NewTicker(50 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.Ctx.Done():
			env.Then(env.Development, func() {
				fmt.Printf("[SSE Connection]退出 KeepAlive: ID:%s\n", c.ConnectionID)
			})
			return
		case <-ticker.C:
			fit.RDB.HExpire(c.Ctx, c.CacheKey, 1*time.Minute, c.ConnectionID)
			c.SendData(EventHeartbeat, map[string]string{"status": "active"})
		}
	}
}

func (c *Connection) SendData(event MessageEventType, data interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Closed {
		return
	}

	msg := Message{
		Event: event,
		Data:  data,
		ID:    c.ConnectionID,
		Retry: 1000 * 10,
	}

	c.C.SSEvent(string(event), msg.Marshal())
	c.C.Writer.Flush()

	c.LastActive = time.Now()
}

func (c *Connection) Close(isWriteClose bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Closed {
		return
	}

	c.Closed = true

	c.Cancel()

	if isWriteClose {
		msg := Message{
			Event: EventClose,
			Data:  "{}",
			ID:    c.ConnectionID,
		}
		c.C.SSEvent(string(EventClose), msg.Marshal())
		c.C.Writer.Flush()
	}
}

func (c *Connection) IsActive() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return !c.Closed && time.Since(c.LastActive) < 30*time.Minute
}

func (c *Connection) UpdateLastActive() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Closed {
		return fmt.Errorf("连接已关闭，无法更新活跃时间")
	}

	env.Then(env.Development, func() {
		fmt.Println("更新连接的最后活跃时间，通常在接收到客户端消息或心跳时调用")
	})

	c.LastActive = time.Now()

	return nil
}
