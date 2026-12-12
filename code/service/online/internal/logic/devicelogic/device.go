package devicelogic

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/online/consts/bizcode"
	"sourcebuild.cn/code/microservices/online/internal/cache"
	"sourcebuild.cn/code/microservices/online/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/online/internal/conn"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
	"sourcebuild.cn/code/microservices/online/internal/types/devicereq"
	"sourcebuild.cn/code/microservices/online/models"
)

type DeviceLogic struct {
	DB *gorm.DB
}

func (l *DeviceLogic) CreateDevice(request devicereq.CreateDeviceRequest) (any, error) {
	device := models.Device{
		Name:       request.Name,
		DeviceType: 1,
		Code:       uuidutil.GenerateShort22(),
	}
	if err := l.DB.Create(&device).Error; err != nil {
		flog.Error("创建设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	cache.CacheDevice(context.Background(), &device)

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "创建成功",
		Result: device,
	}, nil
}

func (l *DeviceLogic) UpdateDevice(id uint, request devicereq.UpdateDeviceRequest) (any, error) {
	var device models.Device
	deviceTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&device, id))
	if err != nil {
		flog.Error("查询设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}
	if deviceTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}

	updates := map[string]interface{}{}
	if request.Name != nil {
		updates["name"] = *request.Name
	}

	if len(updates) > 0 {
		if err = l.DB.Model(&device).Updates(updates).Error; err != nil {
			flog.Error("更新设备失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "更新成功",
	}, nil
}

func (l *DeviceLogic) DeleteDevice(id uint) (any, error) {
	var device models.Device
	deviceTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,code").Take(&device, id))
	if err != nil {
		flog.Error("查询设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	if deviceTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}

	if err = l.DB.Unscoped().Delete(&device).Error; err != nil {
		flog.Error("删除设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	cache.RemoveDeviceCache(context.Background(), device.Code)
	if manager := remotecontrol.Current(); manager != nil {
		manager.RevokeDevice(device.Code)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

func (l *DeviceLogic) GetDevice(id string) (any, error) {
	var row models.Device
	deviceTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&row, id))
	if err != nil {
		flog.Error("查询设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}
	if deviceTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: row,
	}, nil
}

func (l *DeviceLogic) ListDevice(request devicereq.ListDeviceRequest) (any, error) {
	db := l.DB.Model(&models.Device{})
	if request.Name != "" {
		db = db.Where("name LIKE ?", "%"+request.Name+"%")
	}
	if request.Status != nil {
		db = db.Where("status = ?", *request.Status)
	}
	if request.DeviceType != "" {
		db = db.Where("device_type = ?", request.DeviceType)
	}

	var total int64
	var devices []map[string]interface{}

	err := fit.HandleGormQueryError(
		db.Order("id DESC").
			Offset(request.Offset()).
			Limit(request.PageSize).
			Find(&devices).
			Offset(-1).
			Limit(-1).
			Count(&total).Error,
	)
	if err != nil {
		flog.Error("查询设备列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	if len(devices) > 0 {
		deviceCodes := make([]string, 0, len(devices))
		for _, d := range devices {
			if code := fmt.Sprintf("%v", d["code"]); code != "" {
				deviceCodes = append(deviceCodes, code)
			}
		}

		onlineConns := conn.GetServer().IsOnlineBatch(deviceCodes)
		for i, d := range devices {
			code := fmt.Sprintf("%v", d["code"])
			if cn, ok := onlineConns[code]; ok {
				devices[i]["online"] = map[string]interface{}{
					"ip":              cn.IP,
					"instanceId":      cn.InstanceID,
					"connectedAt":     cn.ConnectedAt,
					"lastActive":      cn.GetLastActive(),
					"pendingMessages": cn.PendingMessages(),
				}
			}
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: map[string]interface{}{
			"rows":  devices,
			"total": total,
		},
	}, nil
}

func (l *DeviceLogic) BindDevice(id uint, request devicereq.BindDeviceRequest, ip string) (any, error) {
	var device models.Device
	deviceTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&device, id))
	if err != nil {
		flog.Error("查询设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}
	if deviceTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}
	if device.Status == 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "设备已绑定")
	}

	now := time.Now()
	if err = l.DB.Model(&device).Updates(map[string]interface{}{
		"tenant_id": request.TenantId,
		"user_id":   request.UserId,
		"bind_at":   &now,
		"bind_ip":   ip,
		"status":    1,
	}).Error; err != nil {
		flog.Error("绑定设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "绑定成功",
	}, nil
}

func (l *DeviceLogic) UnbindDevice(id uint) (any, error) {
	var device models.Device
	deviceTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&device, id))
	if err != nil {
		flog.Error("查询设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}
	if deviceTx.RowsAffected == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}
	if device.Status == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "设备未绑定")
	}

	if err := l.DB.Model(&device).Updates(map[string]interface{}{
		"tenant_id": "",
		"user_id":   0,
		"bind_at":   nil,
		"bind_ip":   "",
		"status":    0,
	}).Error; err != nil {
		flog.Error("解绑设备失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败", err)
	}

	if manager := remotecontrol.Current(); manager != nil {
		manager.RevokeDevice(device.Code)
	}
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "解绑成功",
	}, nil
}

func (l *DeviceLogic) GetDeviceAIWindowCount(request devicereq.GetDeviceAIWindowCountRequest) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	deviceInfo, err := cache.GetDeviceCache(ctx, request.DeviceCode)
	if err != nil || deviceInfo == nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备不存在")
	}
	if deviceInfo.S != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "设备未绑定或已被禁用")
	}

	resp, err := conn.SendToDeviceAndWait(request.DeviceCode, conn.ActionGetAIWindowCount, nil, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备不在线或响应超时")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: resp,
	}, nil
}

func (l *DeviceLogic) GetWindowList(deviceCode string) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionGetWindowList, nil, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: resp,
	}, nil
}

func (l *DeviceLogic) CreateWindow(deviceCode string, request devicereq.CreateWindowRequest) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionCreateWindow, request, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: resp,
	}, nil
}

func (l *DeviceLogic) GetWindowDetail(deviceCode string, windowID string) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionGetWindowDetail, map[string]interface{}{
		"id": windowID,
	}, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: resp,
	}, nil
}

func (l *DeviceLogic) SetWindowSpecialDiagnosis(identity remotecontrol.Identity, deviceCode string, request devicereq.SetWindowSpecialDiagnosisRequest) (any, error) {
	admin, err := remotecontrol.IsAdmin(l.DB.Statement.Context, identity)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "校验窗口设置权限失败", err)
	}
	if !admin {
		return fres.ClientErrResp(fres.StatusClientErr, "仅平台管理员可设置专项诊断接单")
	}

	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionSetWindowSpecialDiagnosis, request, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备未响应，请确认设备在线并已更新")
	}

	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "设备响应异常", err)
	}
	if !result.Success {
		if result.Message == "" {
			result.Message = "更新专项接单设置失败"
		}
		return fres.ClientErrResp(fres.StatusClientErr, result.Message)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "设置成功"}, nil
}

func (l *DeviceLogic) SetWindowProxy(deviceCode string, request devicereq.SetWindowProxyRequest) (any, error) {
	proxy := strings.TrimSpace(request.Proxy)
	if len(proxy) > 0 {
		if !isValidProxyFormat(proxy) {
			return fres.ClientErrResp(fres.StatusClientErr, "代理地址格式无效，支持 http://host:port、socks5://host:port 或 host:port")
		}
	}
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionSetWindowProxy, map[string]interface{}{
		"window_id": request.WindowID,
		"proxy":     proxy,
		"username":  strings.TrimSpace(request.Username),
		"password":  request.Password,
	}, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}
	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if json.Unmarshal(resp, &result) != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "设备响应异常")
	}
	if !result.Success {
		if result.Message == "" {
			result.Message = "设置失败"
		}
		return fres.ClientErrResp(fres.StatusClientErr, result.Message)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "代理设置成功",
	}, nil
}

func (l *DeviceLogic) RestartWindow(deviceCode string, windowID string, force bool) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionRestartWindow, map[string]interface{}{
		"window_id": windowID,
		"force":     force,
	}, 30*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}
	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		HasTask bool   `json:"hasTask"`
	}
	if json.Unmarshal(resp, &result) != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "设备响应异常")
	}
	if !result.Success {
		msg := result.Message
		if msg == "" {
			msg = "重启失败"
		}
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    msg,
			Result: map[string]interface{}{"hasTask": result.HasTask},
		}, nil
	}
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "窗口已重启",
	}, nil
}

func (l *DeviceLogic) DeleteWindow(identity remotecontrol.Identity, req devicereq.DeleteWindowRequest) (any, error) {
	ctx := l.DB.Statement.Context
	admin, err := remotecontrol.IsAdmin(ctx, identity)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "校验删除窗口权限失败", err)
	}
	if !admin {
		return fres.ClientErrResp(fres.StatusClientErr, "仅平台管理员可删除设备窗口")
	}

	var device models.Device
	if err := fit.HandleGormQueryError(l.DB.Select("id, code, status").Take(&device, req.DeviceID).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询设备失败", err)
	}
	if device.ID == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "设备不存在")
	}
	if device.Status != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "设备未绑定或已被禁用")
	}

	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	online, err := fit.RDB.HExists(checkCtx, rediskeys.DeviceConnectionsKey(), device.Code).Result()
	cancel()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询设备在线状态失败", err)
	}
	if !online {
		return fres.ClientErrResp(fres.StatusClientErr, "设备不在线")
	}

	resp, err := conn.SendToDeviceAndWait(device.Code, conn.ActionDeleteWindow, map[string]interface{}{
		"window_id": req.WindowID,
	}, 25*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "未收到删除结果，请刷新窗口列表确认")
	}
	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "设备响应异常", err)
	}
	if !result.Success {
		if result.Message == "" {
			result.Message = "删除窗口失败"
		}
		return fres.ClientErrResp(fres.StatusClientErr, result.Message)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "窗口已删除"}, nil
}

func (l *DeviceLogic) GetWindowData(deviceCode string, windowID string) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionGetWindowData, map[string]interface{}{
		"id": windowID,
	}, 15*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}
	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: resp,
	}, nil
}

func (l *DeviceLogic) RestartApp(deviceCode string, force bool) (any, error) {
	resp, err := conn.SendToDeviceAndWait(deviceCode, conn.ActionRestartApp, map[string]interface{}{
		"force": force,
	}, 10*time.Second)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "设备响应超时")
	}
	var result struct {
		Success   bool   `json:"success"`
		Message   string `json:"message"`
		HasTask   bool   `json:"hasTask"`
		TaskCount int    `json:"taskCount"`
	}
	if json.Unmarshal(resp, &result) != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "设备响应异常")
	}
	if !result.Success {
		msg := result.Message
		if msg == "" {
			msg = "重启失败"
		}
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    msg,
			Result: map[string]interface{}{"hasTask": result.HasTask, "taskCount": result.TaskCount},
		}, nil
	}
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "应用正在重启",
	}, nil
}

func isValidProxyFormat(proxy string) bool {
	if len(proxy) > 200 {
		return false
	}
	scheme := ""
	rest := proxy
	if idx := strings.Index(proxy, "://"); idx >= 0 {
		scheme = strings.ToLower(proxy[:idx])
		rest = proxy[idx+3:]
		if scheme != "http" && scheme != "https" && scheme != "socks5" {
			return false
		}
	}
	if strings.ContainsAny(rest, " \t\r\n/@") || strings.Contains(rest, "/") {
		return false
	}
	host, port, err := net.SplitHostPort(rest)
	if err != nil {
		return false
	}
	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return false
	}
	if host == "" {
		return false
	}
	if net.ParseIP(host) == nil {
		if !proxyHostPattern.MatchString(host) {
			return false
		}
	}
	return true
}

var proxyHostPattern = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*$`)
