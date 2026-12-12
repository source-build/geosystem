package remotecontrol

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/redis/go-redis/v9"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/online/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/online/internal/svc"
	"sourcebuild.cn/code/microservices/online/models"
)

type Identity struct {
	UserID     uint   `json:"user_id"`
	TenantID   string `json:"tenant_id"`
	PlatformID string `json:"platform_id"`
}

type Session struct {
	ID           string      `json:"session_id"`
	Identity     Identity    `json:"identity"`
	DeviceID     uint        `json:"device_id"`
	DeviceCode   string      `json:"device_code"`
	ConnectionID string      `json:"connection_id"`
	Origin       string      `json:"origin"`
	ExpiresAt    int64       `json:"expires_at"`
	TicketHash   string      `json:"ticket_hash"`
	ICEServers   []ICEServer `json:"ice_servers"`
}

type Manager struct {
	Svc         *svc.ServiceContext
	mu          sync.Mutex
	controllers map[string]*controller
	ready       atomic.Bool
	ctx         context.Context
	cancel      context.CancelFunc
}

var current atomic.Pointer[Manager]

func New(service *svc.ServiceContext) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{Svc: service, controllers: make(map[string]*controller), ctx: ctx, cancel: cancel}
	current.Store(m)
	if service.Redis != nil {
		go m.subscribe()
	}
	return m
}

func Current() *Manager { return current.Load() }

func randomID() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func ticketHash(ticket string) string {
	sum := sha256.Sum256([]byte(ticket))
	return hex.EncodeToString(sum[:])
}

func ValidID(id string) bool {
	if len(id) != 64 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func IsAdmin(ctx context.Context, identity Identity) (bool, error) {
	if identity.UserID == 0 || !strings.HasPrefix(identity.PlatformID, "1") {
		return false, nil
	}
	if identity.UserID == 1 {
		return true, nil
	}
	client, err := frpc.NewClient("authentication")
	if err != nil {
		return false, err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	result, err := authenticationpb.NewPolicyGroupClient(client).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(identity.UserID)})
	if err != nil {
		return false, err
	}
	if result.GetCode() != 0 {
		return false, denied("查询远控权限失败")
	}
	var roles []string
	if err := json.Unmarshal(result.GetResult(), &roles); err != nil {
		return false, err
	}
	for _, role := range roles {
		if role == "root" {
			return true, nil
		}
	}
	return false, nil
}

func (m *Manager) Authorize(ctx context.Context, identity Identity, deviceID uint) (models.Device, error) {
	var device models.Device
	if identity.UserID == 0 || identity.PlatformID == "" {
		return device, denied("远控身份无效")
	}
	if err := enforceRemote(ctx, identity); err != nil {
		return device, err
	}
	if !strings.HasPrefix(identity.PlatformID, "1") {
		return device, denied("仅管理员可远控应用")
	}
	if err := fit.HandleGormQueryError(m.Svc.DB.WithContext(ctx).Select("id, tenant_id, user_id, code, device_type, status").Take(&device, deviceID).Error); err != nil {
		return device, err
	}
	if device.ID == 0 || device.Status != 1 {
		return device, denied("设备不存在、未绑定或已禁用")
	}
	admin, err := IsAdmin(ctx, identity)
	if err != nil {
		return device, err
	}
	if !admin {
		return device, denied("仅平台管理员可远控应用")
	}
	if device.DeviceType != 1 && device.DeviceType != 2 {
		return device, denied("设备类型不支持远控")
	}
	return device, nil
}

func (m *Manager) onlineConnection(ctx context.Context, code string) (string, error) {
	raw, err := fit.RDB.HGet(ctx, rediskeys.DeviceConnectionsKey(), code).Result()
	if err == redis.Nil {
		return "", denied("设备不在线")
	}
	if err != nil {
		return "", err
	}
	var record struct {
		ConnectionID string `json:"connId"`
	}
	if json.Unmarshal([]byte(raw), &record) != nil || record.ConnectionID == "" {
		return "", denied("设备连接无效")
	}
	return record.ConnectionID, nil
}

const reserveScript = `
if redis.call('EXISTS', KEYS[3]) == 1 then return 0 end
redis.call('SET', KEYS[1], ARGV[1], 'PX', 30000)
redis.call('SET', KEYS[2], ARGV[2], 'PX', 30000)
redis.call('SET', KEYS[3], ARGV[2], 'PX', 30000)
return 1`

func (m *Manager) Create(ctx context.Context, identity Identity, deviceID uint, origin string) (*Session, string, error) {
	if m.Svc.Redis == nil || m.Svc.DB == nil || !m.ready.Load() {
		return nil, "", denied("远控服务尚未就绪")
	}
	if !AllowedOrigin(origin) {
		return nil, "", denied("远控页面来源无效，请从Web设备管理连接")
	}
	if !m.allowRate(ctx, "create:"+strconv.FormatUint(uint64(identity.UserID), 10), 6) {
		return nil, "", denied("连接过于频繁，请稍后重试")
	}
	device, err := m.Authorize(ctx, identity, deviceID)
	if err != nil {
		return nil, "", err
	}
	connectionID, err := m.onlineConnection(ctx, device.Code)
	if err != nil {
		return nil, "", err
	}
	id, err := randomID()
	if err != nil {
		return nil, "", err
	}
	ticket, err := randomID()
	if err != nil {
		return nil, "", err
	}
	expires := time.Now().Add(sessionDuration()).UnixMilli()
	ice, err := iceServers(expires, id)
	if err != nil {
		return nil, "", err
	}
	session := &Session{ID: id, Identity: identity, DeviceID: device.ID, DeviceCode: device.Code, ConnectionID: connectionID, Origin: origin, ExpiresAt: expires, TicketHash: ticketHash(ticket), ICEServers: ice}
	raw, err := json.Marshal(session)
	if err != nil {
		return nil, "", err
	}
	keys := []string{rediskeys.RemoteSessionKey(id), rediskeys.RemoteTicketKey(session.TicketHash), rediskeys.RemoteDeviceKey(device.Code)}
	result, err := m.Svc.Redis.Eval(ctx, reserveScript, keys, string(raw), id).Int()
	if err != nil {
		return nil, "", err
	}
	if result != 1 {
		return nil, "", denied("设备已有远控会话，请先结束或等待过期")
	}
	return session, ticket, nil
}

func (m *Manager) load(ctx context.Context, id string) (*Session, string, error) {
	if !ValidID(id) {
		return nil, "", denied("远控会话无效")
	}
	raw, err := fit.RDB.Get(ctx, rediskeys.RemoteSessionKey(id)).Result()
	if err == redis.Nil {
		return nil, "", denied("远控会话已结束或过期")
	}
	if err != nil {
		return nil, "", err
	}
	var session Session
	if json.Unmarshal([]byte(raw), &session) != nil || session.ID != id || time.Now().UnixMilli() >= session.ExpiresAt {
		return nil, "", denied("远控会话已过期")
	}
	return &session, raw, nil
}

const consumeScript = `
if redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end
if redis.call('GET', KEYS[2]) ~= ARGV[2] then return 0 end
if redis.call('GET', KEYS[3]) ~= ARGV[1] then return 0 end
redis.call('DEL', KEYS[1])
redis.call('PEXPIRE', KEYS[2], 20000)
redis.call('PEXPIRE', KEYS[3], 20000)
return 1`

func (m *Manager) authenticate(ctx context.Context, ticket, origin string) (*Session, string, error) {
	if !ValidID(ticket) {
		return nil, "", denied("远控票据无效")
	}
	hash := ticketHash(ticket)
	id, err := fit.RDB.Get(ctx, rediskeys.RemoteTicketKey(hash)).Result()
	if err != nil {
		return nil, "", denied("远控票据已使用或过期")
	}
	session, raw, err := m.load(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if session.TicketHash != hash || !matchesOrigin(session.Origin, origin) {
		return nil, "", denied("远控票据或页面来源不匹配")
	}
	if _, err = m.Authorize(ctx, session.Identity, session.DeviceID); err != nil {
		return nil, "", err
	}
	connection, err := m.onlineConnection(ctx, session.DeviceCode)
	if err != nil || connection != session.ConnectionID {
		return nil, "", denied("设备连接已变化，请重新连接")
	}
	keys := []string{rediskeys.RemoteTicketKey(hash), rediskeys.RemoteSessionKey(id), rediskeys.RemoteDeviceKey(session.DeviceCode)}
	result, err := m.Svc.Redis.Eval(ctx, consumeScript, keys, id, raw).Int()
	if err != nil || result != 1 {
		return nil, "", denied("远控票据已失效")
	}
	return session, raw, nil
}

const touchScript = `
if redis.call('GET',KEYS[1]) ~= ARGV[1] or redis.call('GET',KEYS[2]) ~= ARGV[2] then return 0 end
redis.call('PEXPIRE',KEYS[1],20000)
redis.call('PEXPIRE',KEYS[2],20000)
return 1`

func (m *Manager) touch(ctx context.Context, s *Session, raw string) error {
	if time.Now().UnixMilli() >= s.ExpiresAt {
		return denied("远控会话已到期")
	}
	if _, err := m.Authorize(ctx, s.Identity, s.DeviceID); err != nil {
		return err
	}
	connection, err := m.onlineConnection(ctx, s.DeviceCode)
	if err != nil || connection != s.ConnectionID {
		return denied("设备已断线或重连")
	}
	result, err := m.Svc.Redis.Eval(ctx, touchScript, []string{rediskeys.RemoteSessionKey(s.ID), rediskeys.RemoteDeviceKey(s.DeviceCode)}, raw, s.ID).Int()
	if err != nil || result != 1 {
		return denied("远控租约已失效")
	}
	return nil
}

const endScript = `
if redis.call('GET',KEYS[1]) ~= ARGV[1] then return 0 end
redis.call('DEL',KEYS[1],KEYS[3])
if redis.call('GET',KEYS[2]) == ARGV[2] then redis.call('DEL',KEYS[2]) end
return 1`

func (m *Manager) End(ctx context.Context, s *Session, reason string) error {
	raw, _ := json.Marshal(s)
	_, err := m.Svc.Redis.Eval(ctx, endScript, []string{rediskeys.RemoteSessionKey(s.ID), rediskeys.RemoteDeviceKey(s.DeviceCode), rediskeys.RemoteTicketKey(s.TicketHash)}, string(raw), s.ID).Result()
	m.mu.Lock()
	local := m.controllers[s.ID]
	m.mu.Unlock()
	if local != nil {
		local.deliver(Signal{SessionID: s.ID, Type: "close", Reason: reason})
	}
	_ = m.sendDevice(s, "remote_stop", map[string]any{"session_id": s.ID, "reason": reason})
	m.publish(ctx, Signal{SessionID: s.ID, Type: "close", Reason: reason})
	return err
}

func (m *Manager) Revoke(ctx context.Context, identity Identity, id string) error {
	session, _, err := m.load(ctx, id)
	if err != nil {
		var request *RequestError
		if errors.As(err, &request) {
			return nil
		}
		return err
	}
	if session.Identity.UserID != identity.UserID || session.Identity.TenantID != identity.TenantID || session.Identity.PlatformID != identity.PlatformID {
		admin, e := IsAdmin(ctx, identity)
		if e != nil {
			return e
		}
		if !admin {
			return denied("无权结束此远控会话")
		}
	}
	return m.End(ctx, session, "远控已由操作员结束")
}

func (m *Manager) RevokeDevice(code string) {
	if m == nil || m.Svc.Redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	id, err := fit.RDB.Get(ctx, rediskeys.RemoteDeviceKey(code)).Result()
	if err != nil {
		return
	}
	session, _, err := m.load(ctx, id)
	if err != nil {
		return
	}
	m.End(ctx, session, "设备状态已变化")
}

func (m *Manager) DeviceDisconnected(code, connectionID string) {
	if m == nil || m.Svc.Redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	id, err := fit.RDB.Get(ctx, rediskeys.RemoteDeviceKey(code)).Result()
	if err != nil {
		return
	}
	s, _, err := m.load(ctx, id)
	if err != nil || s.ConnectionID != connectionID {
		return
	}
	m.End(ctx, s, "设备连接已断开")
}

const rateScript = `local n=redis.call('INCR',KEYS[1]);if n==1 then redis.call('EXPIRE',KEYS[1],60) end;return n`

func (m *Manager) allowRate(ctx context.Context, identity string, limit int) bool {
	count, err := m.Svc.Redis.Eval(ctx, rateScript, []string{rediskeys.RemoteRateKey(identity)}).Int()
	return err == nil && count <= limit
}
