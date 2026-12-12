package sse

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

type Server struct {
	connections map[string]*Connection
	mutex       sync.RWMutex
	ctx         context.Context
}

type NewConnectOptions struct {
	UserID     string
	DeviceType string
	IP         string
}

func NewServer(ctx context.Context) *Server {
	return &Server{
		connections: make(map[string]*Connection),
		ctx:         ctx,
	}
}

func (s *Server) Start() {
	go s.cleanupRoutine()

	fmt.Println("SSE服务器启动成功")
}

func (s *Server) HandleConnection(opt NewConnectOptions, c *gin.Context) {
	if opt.UserID == "" {
		return
	}

	connId := uuidutil.GenerateShort22()
	instanceID := viper.GetString("service.port")
	clientIP := opt.IP

	redisUserConKey := UserConnectionKey(opt.UserID)
	redisUserListKey := OnlineUserListKey()

	conn := NewConnection(ConnectionOptions{
		ConnectionID: connId,
		UserID:       opt.UserID,
		DeviceType:   opt.DeviceType,
		InstanceID:   instanceID,
		IP:           clientIP,
		CacheKey:     redisUserConKey,
	})

	conn.C = c

	cacheValue := UserConnectCacheType{
		Sid: instanceID,
		Dt:  opt.DeviceType,
	}
	fit.RDB.HSet(s.ctx, redisUserConKey, connId, cacheValue.Marshal())
	fit.RDB.HExpire(s.ctx, redisUserConKey, 1*time.Minute, connId)

	fit.RDB.ZAdd(s.ctx, redisUserListKey, redis.Z{
		Member: conn.UserID,
		Score:  float64(time.Now().Unix()),
	})

	s.addConnection(conn)

	s.setSSEHeaders(c)

	conn.SendData(EventConnect, map[string]interface{}{
		"userId":     conn.UserID,
		"timestamp":  time.Now().Unix(),
		"serverTime": time.Now().Format(time.RFC3339),
	})

	env.Then(env.Development, func() {
		fmt.Println("SSE连接建立:", conn.ConnectionID, conn.UserID, conn.DeviceType, conn.IP)
	})

	defer func() {
		fit.RDB.HDel(s.ctx, redisUserConKey, conn.ConnectionID)
		fit.RDB.ZRem(s.ctx, redisUserListKey, conn.UserID)
	}()

	select {
	case <-c.Request.Context().Done():
		env.Then(env.Development, func() {
			fmt.Printf("[SSE]客户端断开连接: %s\n", conn.ConnectionID)
		})
		conn.Close(false)

	case <-conn.Ctx.Done():
		env.Then(env.Development, func() {
			fmt.Printf("连接上下文取消信号: %s\n", conn.ConnectionID)
		})
		return
	}

	s.removeConnection(conn.ConnectionID)

	env.Then(env.Development, func() {
		fmt.Printf("SSE连接关闭: %s, 用户: %s,持续时间: %v\n", conn.ConnectionID, conn.UserID, time.Since(conn.ConnectedAt))
	})
}

func (s *Server) BroadcastToUser(userID string, data interface{}) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	sentCount := 0
	for _, conn := range s.connections {
		if conn.UserID == userID && conn.IsActive() {
			conn.SendData(EventMessage, data)
			sentCount++
		}
	}

	if sentCount == 0 {
		log.Printf("用户%s没有活跃连接，消息发送失败", userID)
	}

	return nil
}

func (s *Server) BroadcastToConnection(connID string, data interface{}) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	conn, exists := s.connections[connID]
	if !exists || !conn.IsActive() {
		return fmt.Errorf("连接ID %s 不存在或已过期", connID)
	}

	conn.SendData(EventMessage, data)

	return nil
}

func (s *Server) cleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			env.Then(env.Development, func() {
				log.Printf("清理协程收到退出信号")
			})
			return
		case <-ticker.C:
			s.cleanupExpiredConnections()
		}
	}
}

func (s *Server) cleanupExpiredConnections() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	removedCount := 0
	for connID, conn := range s.connections {
		if !conn.IsActive() {
			conn.Close(true)
			delete(s.connections, connID)
			removedCount++
			env.Then(env.Development, func() {
				log.Printf("清理过期连接: %s, 用户: %s, 最后活跃: %v", connID, conn.UserID, time.Since(conn.LastActive))
			})
		}
	}

	if removedCount > 0 {
		env.Then(env.Development, func() {
			log.Printf("本次清理了%d个过期连接", removedCount)
		})
	}
}

func (s *Server) addConnection(conn *Connection) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.connections[conn.ConnectionID] = conn
}

func (s *Server) removeConnection(connID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.connections, connID)
}

func (s *Server) setSSEHeaders(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Access-Control-Allow-Headers", "Cache-Control")
	c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
}
