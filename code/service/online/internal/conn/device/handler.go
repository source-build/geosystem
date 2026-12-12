package device

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/gorilla/websocket"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/onlinepub"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/online/internal/cache"
	"sourcebuild.cn/code/microservices/online/internal/conn"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
	"sourcebuild.cn/code/microservices/online/models"
)

type ConnectParams struct {
	DeviceCode  string
	MachineCode string
}

var deviceResponseChannel = ""

func HandleConnection(params ConnectParams, c *gin.Context) {
	ip := c.ClientIP()

	if env.IsDevelopment() {
		rateLimitKey := RateLimitKey(ip)
		rCtx, rCancel := context.WithTimeout(context.Background(), time.Second*3)
		count, _ := fit.RDB.Incr(rCtx, rateLimitKey).Result()
		if count == 1 {
			fit.RDB.Expire(rCtx, rateLimitKey, time.Minute)
		}
		rCancel()
		if count > 5 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "请求过于频繁，请稍后再试"})
			return
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	deviceInfo, err := cache.GetDeviceCache(ctx, params.DeviceCode)
	if err != nil {
		flog.Error("获取设备缓存失败", zap.Error(err))
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备不存在"})
		return
	}

	if deviceInfo == nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备不存在"})
		return
	}

	if deviceInfo.S == 0 {
		deviceInfo.S = 1
		deviceInfo.Mc = params.MachineCode
		cache.UpdateDeviceCache(ctx, params.DeviceCode, deviceInfo)

		go func() {
			err := fit.DB.Model(&models.Device{}).
				Where("code = ? AND status = ?", params.DeviceCode, 0).
				Updates(map[string]interface{}{"status": 1, "machine_code": params.MachineCode}).Error
			if err != nil {
				flog.Error("异步更新设备状态失败", zap.String("deviceCode", params.DeviceCode), zap.Error(err))
			}
		}()
	}

	if deviceInfo.S != 1 {
		if deviceInfo.S == 2 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "当前设备已被禁用，无法连接"})
			return
		}
	}

	if deviceInfo.Mc != params.MachineCode {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备已被其他机器（电脑）绑定，每个设备码只能绑定一台电脑"})
		return
	}

	deviceCode := params.DeviceCode

	wsConn, err := conn.WSUpgrade(c)
	if err != nil {
		return
	}

	connId := uuidutil.GenerateShort22()
	instanceID := viper.GetString("service.port")

	sender := conn.NewWSSender(wsConn)

	cn := conn.NewConnection(conn.ConnectionOptions{
		ConnectionID: connId,
		OwnerID:      deviceCode,
		DeviceType:   "desktop",
		Protocol:     "ws",
		InstanceID:   instanceID,
		IP:           c.ClientIP(),
	}, sender)

	conn.GetServer().AddDeviceConnection(deviceCode, cn)

	redisKey := DeviceOnlineKey()
	cacheValue, _ := json.Marshal(map[string]string{
		"sid":    instanceID,
		"connId": connId,
		"p":      "ws",
		"ip":     cn.IP,
	})
	fit.RDB.HSet(c.Request.Context(), redisKey, deviceCode, string(cacheValue))
	fit.RDB.HExpire(c.Request.Context(), redisKey, 120*time.Second, deviceCode)

	fit.RDB.RPush(c.Request.Context(), DeviceOnlineListKey(), deviceCode)

	var ipLocation map[string]string
	if rpcConn, err := frpc.NewClient("user"); err == nil {
		resp, err := userpb.NewIpLocationClient(rpcConn).GetIpLocation(context.Background(), &userpb.GetIpLocationRequest{Ip: cn.IP})
		rpcConn.Close()
		if err == nil {
			ipLocation = map[string]string{
				"country":   resp.Country,
				"provinces": resp.Provinces,
				"city":      resp.City,
			}
		}
	}

	cn.SendData(conn.EventConnect, "", map[string]interface{}{
		"connectionId": cn.ConnectionID,
		"deviceCode":   deviceCode,
		"instanceId":   instanceID,
		"ip":           cn.IP,
		"ipLocation":   ipLocation,
		"machineCode":  params.MachineCode,
		"timestamp":    time.Now().Unix(),
	})

	env.Then(env.Development, func() {
		fmt.Printf("[WS Device]连接建立: %s, 设备码: %s, IP: %s\n", cn.ConnectionID, deviceCode, cn.IP)
	})

	go pingPump(cn, wsConn, redisKey, deviceCode)

	go readPump(cn, wsConn, redisKey, deviceCode)

	<-cn.Ctx.Done()

	conn.GetServer().RemoveDeviceConnection(deviceCode, cn)

	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 3*time.Second)
	if manager := remotecontrol.Current(); manager != nil {
		manager.DeviceDisconnected(deviceCode, connId)
		manager.ReleaseDeviceConnection(cleanupCtx, deviceCode, connId)
	}
	fit.RDB.LRem(cleanupCtx, DeviceOnlineListKey(), 1, deviceCode)
	cleanupCancel()

	persistDeviceLastActive(deviceCode, cn.GetLastActive())

	env.Then(env.Development, func() {
		fmt.Printf("[WS Device]连接关闭: %s, 设备码: %s, 持续时间: %v\n", cn.ConnectionID, deviceCode, time.Since(cn.ConnectedAt))
	})
}

func persistDeviceLastActive(deviceCode string, lastActive time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	lastActive = lastActive.Truncate(time.Microsecond)
	err := fit.DB.WithContext(ctx).Model(&models.Device{}).
		Where("code = ? AND (last_active_at IS NULL OR last_active_at < ?)", deviceCode, lastActive).
		UpdateColumn("last_active_at", lastActive).Error
	if err != nil {
		flog.Error("保存设备最后活跃时间失败", zap.String("deviceCode", deviceCode), zap.Error(err))
	}
}

func pingPump(cn *conn.Connection, wsConn *websocket.Conn, redisKey string, deviceCode string) {
	ticker := time.NewTicker(50 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-cn.Ctx.Done():
			return
		case <-ticker.C:
			err := wsConn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second))
			if err != nil {
				return
			}
		}
	}
}

func readPump(cn *conn.Connection, wsConn *websocket.Conn, redisKey string, deviceCode string) {
	if deviceResponseChannel == "" {
		deviceResponseChannel = onlinepub.DeviceResponseChannel()
	}

	defer func() {
		cn.Close(false)
	}()

	wsConn.SetReadLimit(32 << 20)
	if err := wsConn.SetReadDeadline(time.Now().Add(120 * time.Second)); err != nil {
		return
	}

	wsConn.SetPongHandler(func(string) error {
		if err := wsConn.SetReadDeadline(time.Now().Add(120 * time.Second)); err != nil {
			return err
		}
		_ = cn.UpdateLastActive()
		fit.RDB.HExpire(cn.Ctx, redisKey, 120*time.Second, deviceCode)
		return nil
	})

	for {
		_, msg, err := wsConn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				env.Then(env.Development, func() {
					fmt.Printf("[WS Device]异常关闭: %s, err: %v\n", cn.ConnectionID, err)
				})
			}
			return
		}

		var clientMsg conn.ClientMessage
		if json.Unmarshal(msg, &clientMsg) != nil {
			continue
		}

		if clientMsg.RequestID != "" {
			if conn.IsForwardedRequest(clientMsg.RequestID) {
				respData, _ := json.Marshal(map[string]interface{}{
					"requestId": clientMsg.RequestID,
					"data":      clientMsg.Data,
				})
				fit.RDB.Publish(context.Background(), deviceResponseChannel, string(respData))
				conn.RemoveForwardedRequest(clientMsg.RequestID)
			} else {
				conn.ResolvePendingRequest(clientMsg.RequestID, clientMsg.Data)
			}
			continue
		}

		router.Dispatch(cn, clientMsg)

		if err = wsConn.SetReadDeadline(time.Now().Add(120 * time.Second)); err != nil {
			return
		}
		_ = cn.UpdateLastActive()
	}
}
