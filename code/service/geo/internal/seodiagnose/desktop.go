package seodiagnose

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
)

const (
	desktopReserveAction = "reserve_baidu_seo_capture"
	desktopCaptureAction = "run_baidu_seo_capture"
)

var (
	errNoSystemDesktop = errors.New("no online system desktop available")
	errDesktopBusy     = errors.New("system desktop busy")
)

type desktopCaptureResponse struct {
	Keyword string `json:"keyword"`
	Status  string `json:"status"`
	Pages   []struct {
		Keyword string `json:"keyword"`
		Page    int    `json:"page"`
		Rows    []struct {
			Position  int    `json:"pagePosition"`
			Type      string `json:"type"`
			Title     string `json:"title"`
			Snippet   string `json:"snippet"`
			TargetURL string `json:"targetUrl"`
		} `json:"rows"`
	} `json:"pages"`
}

func searchDesktop(ctx context.Context, keyword, kind, website, brand string, tracked []string, limit int) Query {
	query := Query{Keyword: keyword, Kind: kind, Status: "failed", Source: "desktop", Results: []Result{}}
	fail := func(message string) Query {
		query.Error = message
		query.CaptureError = message
		return query
	}

	conn, err := frpc.NewClient("online")
	if err != nil {
		return fail("无法连接桌面设备服务")
	}
	defer conn.Close()
	client := onlinepb.NewDeviceClient(conn)

	deviceCode, reservationID, err := reserveSEOCaptureDevice(ctx, client)
	if errors.Is(err, errNoSystemDesktop) {
		return fail("暂无可用的系统桌面设备")
	}
	if errors.Is(err, errDesktopBusy) {
		return fail("在线系统桌面设备正在执行其他任务")
	}
	if err != nil {
		flog.Warn("[mq] SEO desktop selection failed", zap.Error(err))
		return fail("查询系统桌面设备失败")
	}

	pageCount := (limit + 9) / 10
	payload, err := json.Marshal(struct {
		Keyword       string `json:"keyword"`
		PageCount     int    `json:"page_count"`
		ReservationID string `json:"reservation_id"`
	}{Keyword: keyword, PageCount: pageCount, ReservationID: reservationID})
	if err != nil {
		return fail("无法生成桌面补采任务")
	}
	replyTimeoutSeconds := int32(pageCount*60 + 15)
	rpcCtx, cancel := context.WithTimeout(ctx, time.Duration(replyTimeoutSeconds+3)*time.Second)
	defer cancel()
	response, err := client.SendDeviceRequest(rpcCtx, &onlinepb.SendDeviceRequestRequest{
		DeviceCode: deviceCode, Action: desktopCaptureAction, Data: string(payload), TimeoutSeconds: replyTimeoutSeconds,
	})
	if err != nil {
		return fail("桌面补采未返回，设备可能离线或尚未更新")
	}

	return decodeDesktopCapture(query, response.Data, website, brand, tracked, limit)
}

func decodeDesktopCapture(query Query, payload, website, brand string, tracked []string, limit int) Query {
	fail := func(message string) Query {
		query.Error = message
		query.CaptureError = message
		return query
	}

	pageCount := (limit + 9) / 10
	var capture desktopCaptureResponse
	if len(payload) > 4*1024*1024 || json.Unmarshal([]byte(payload), &capture) != nil ||
		capture.Keyword != query.Keyword || len(capture.Pages) > pageCount {
		return fail("桌面补采返回了无效结果")
	}

	if capture.Status != "success" {
		query.CaptureError = desktopCaptureError(capture.Status)
	}
	if len(capture.Pages) == 0 {
		if query.CaptureError == "" {
			return fail("桌面补采未取得可用页面")
		}
		return fail(query.CaptureError)
	}

	rows := make([]upstreamResult, 0, limit)
	for index, page := range capture.Pages {
		if page.Page != index+1 || page.Keyword != query.Keyword || len(page.Rows) == 0 || len(page.Rows) > 50 {
			return fail("桌面补采返回的关键词或页码不一致")
		}
		for _, row := range page.Rows {
			if row.Type != "organic" && row.Type != "ad" {
				row.Type = "other"
			}
			rows = append(rows, upstreamResult{Rank: row.Position, Type: row.Type, Title: row.Title, Snippet: row.Snippet, URL: row.TargetURL})
		}
	}
	query.CapturedPages = len(capture.Pages)
	query.CaptureIncomplete = capture.Status != "success" || query.CapturedPages < pageCount
	return summarizeSearchRows(query, rows, website, brand, tracked, limit)
}

func reserveSEOCaptureDevice(ctx context.Context, client onlinepb.DeviceClient) (string, string, error) {
	seen := make(map[string]bool)
	var lastErr error
	busy := false

	for attempt := 0; attempt < 4; attempt++ {
		rpcCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		device, err := client.GetIdleDevice(rpcCtx, &onlinepb.GetIdleDeviceRequest{})
		cancel()
		if err != nil {
			return "", "", err
		}
		if !device.Available || device.DeviceCode == "" {
			break
		}

		deviceCode := device.DeviceCode
		if seen[deviceCode] {
			continue
		}
		seen[deviceCode] = true

		raw, err := fit.RDB.HGet(ctx, rediskeys.DeviceRegistryKey("online"), deviceCode).Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			return "", "", fmt.Errorf("read online device registry: %w", err)
		}

		var registration struct {
			Status uint8 `json:"s"`
			Type   uint8 `json:"dt"`
		}
		if err := json.Unmarshal([]byte(raw), &registration); err != nil {
			return "", "", fmt.Errorf("decode online device registry: %w", err)
		}
		if registration.Type != 1 || registration.Status != 1 {
			continue
		}

		reserveCtx, cancelReserve := context.WithTimeout(ctx, 5*time.Second)
		response, err := client.SendDeviceRequest(reserveCtx, &onlinepb.SendDeviceRequestRequest{
			DeviceCode: deviceCode, Action: desktopReserveAction, Data: "{}", TimeoutSeconds: 4,
		})
		cancelReserve()
		if err != nil {
			lastErr = fmt.Errorf("request desktop reservation: %w", err)
			continue
		}

		var reply struct {
			Success       bool   `json:"success"`
			Status        string `json:"status"`
			ReservationID string `json:"reservation_id"`
		}
		if err := json.Unmarshal([]byte(response.Data), &reply); err != nil {
			lastErr = fmt.Errorf("decode desktop reservation: %w", err)
			continue
		}
		if reply.Success && reply.ReservationID != "" {
			return deviceCode, reply.ReservationID, nil
		}
		if reply.Status == "busy" {
			busy = true
		} else {
			lastErr = errors.New("desktop did not confirm reservation")
		}
	}

	if lastErr != nil {
		return "", "", lastErr
	}
	if busy {
		return "", "", errDesktopBusy
	}
	return "", "", errNoSystemDesktop
}

const CaptureBusyMessage = "系统繁忙，请稍后重试（SEO-001）"

func desktopCaptureError(status string) string {
	switch status {
	case "challenge":
		return CaptureBusyMessage
	case "busy":
		return "桌面设备正在执行其他任务"
	case "reservation_expired":
		return "桌面补采接单凭证已过期"
	case "navigation_timeout":
		return "桌面端加载百度页面超时"
	case "result_timeout":
		return "桌面端读取百度页面结果超时"
	case "timeout":
		return "桌面端等待百度结果超时"
	case "empty":
		return "桌面端未读到自然搜索结果"
	default:
		return "桌面端未能打开或采集百度页面"
	}
}
