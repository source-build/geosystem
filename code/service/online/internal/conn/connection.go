package conn

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Connection struct {
	ConnectionID string `json:"connectionId"`
	DeviceType   string `json:"deviceType"`
	Protocol     string `json:"protocol"`
	InstanceID   string `json:"instanceId"`
	IP           string `json:"ip"`
	OwnerID      string `json:"ownerId"`

	ConnectedAt time.Time `json:"connectedAt"`
	LastActive  time.Time `json:"lastActive"`

	sender MessageSender

	Ctx    context.Context
	Cancel context.CancelFunc

	mutex  sync.RWMutex
	Closed bool

	sendCh chan []byte

	meta     map[string]any
	metaSync sync.RWMutex
}

func NewConnection(options ConnectionOptions, sender MessageSender) *Connection {
	ctx, cancel := context.WithCancel(context.Background())
	cn := &Connection{
		ConnectionID: options.ConnectionID,
		OwnerID:      options.OwnerID,
		DeviceType:   options.DeviceType,
		Protocol:     options.Protocol,
		InstanceID:   options.InstanceID,
		IP:           options.IP,

		LastActive:  time.Now(),
		ConnectedAt: time.Now(),

		sender: sender,

		Ctx:    ctx,
		Cancel: cancel,

		Closed: false,

		sendCh: make(chan []byte, 128),
		meta:   make(map[string]any),
	}

	go cn.writePump()

	return cn
}

func (c *Connection) writePump() {
	for {
		select {
		case data, ok := <-c.sendCh:
			if !ok {
				return
			}
			if err := c.sender.Send(data); err != nil {
				c.Close(false)
				return
			}
			_ = c.UpdateLastActive()
		case <-c.Ctx.Done():
			for {
				select {
				case data, ok := <-c.sendCh:
					if !ok {
						return
					}
					if err := c.sender.Send(data); err != nil {
						return
					}
				default:
					return
				}
			}
		}
	}
}

func (c *Connection) SendData(event MessageEventType, action MessageAction, data interface{}) {
	defer func() {
		recover()
	}()

	msg := Message{
		Event:  event,
		Action: action,
		Data:   data,
		ID:     c.ConnectionID,
	}

	select {
	case c.sendCh <- []byte(msg.Marshal()):
	case <-c.Ctx.Done():
	}
}

func (c *Connection) TrySendData(event MessageEventType, action MessageAction, data interface{}) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	if c.Closed {
		return false
	}
	message := Message{Event: event, Action: action, Data: data, ID: c.ConnectionID}
	select {
	case c.sendCh <- []byte(message.Marshal()):
		return true
	default:
		return false
	}
}

func (c *Connection) Close(isWriteClose bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Closed {
		return
	}

	c.Closed = true

	if isWriteClose {
		msg := Message{
			Event: EventClose,
			Data:  "{}",
			ID:    c.ConnectionID,
		}
		select {
		case c.sendCh <- []byte(msg.Marshal()):
		default:
		}
	}

	close(c.sendCh)
	c.Cancel()
	_ = c.sender.Close()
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

	c.LastActive = time.Now()

	return nil
}

func (c *Connection) GetLastActive() time.Time {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.LastActive
}

func (c *Connection) PendingMessages() int {
	return len(c.sendCh)
}

func (c *Connection) SetMeta(key string, value any) {
	c.metaSync.Lock()
	c.meta[key] = value
	c.metaSync.Unlock()
}

func (c *Connection) GetMeta(key string) (any, bool) {
	c.metaSync.RLock()
	v, ok := c.meta[key]
	c.metaSync.RUnlock()
	return v, ok
}

func (c *Connection) DelMeta(key string) {
	c.metaSync.Lock()
	delete(c.meta, key)
	c.metaSync.Unlock()
}
