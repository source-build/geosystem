package specialdiagnosis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

const (
	specialCaptureTimeout = 15 * time.Minute
	specialCaptureLease   = specialCaptureTimeout + 2*time.Minute
)

func (w *Worker) collectNext(ctx context.Context, taskID uint, wakeRetry func(uint)) (uint, error) {
	var capture models.SpecialDiagnosisCapture
	err := w.DB.WithContext(ctx).Raw(`UPDATE `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c
		SET status = 'running', updated_at = now(), lease_token = ?, lease_until = now() + interval '1 second' * ?
		WHERE id = (SELECT candidate.id FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` candidate
		    JOIN `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w ON w.id = candidate.word_id AND w.deleted_at IS NULL
		    JOIN `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+` t ON t.id = w.task_id AND t.deleted_at IS NULL
		    WHERE t.funding_status = 'active' AND candidate.deleted_at IS NULL`+taskCondition("t.id", taskID)+`
		      AND candidate.status = 'queued' AND candidate.available_at <= now() AND candidate.wait_until > now()
		    ORDER BY candidate.available_at, candidate.id LIMIT 1 FOR UPDATE OF candidate SKIP LOCKED)
		RETURNING c.id, c.word_id, c.platform, c.wait_until, c.lease_until, c.lease_token`, uuidutil.GenerateShort22(), int(specialCaptureLease/time.Second)).Scan(&capture).Error
	if err != nil || capture.ID == 0 {
		return 0, err
	}
	if capture.WaitUntil == nil || capture.LeaseUntil == nil {
		return taskID, fmt.Errorf("special diagnosis capture %d is missing a deadline", capture.ID)
	}

	var word models.SpecialDiagnosisWord
	if err := w.DB.WithContext(ctx).Select("id", "keyword", "task_id").Take(&word, capture.WordID).Error; err != nil {
		return taskID, err
	}
	answer, status, reason, dispatchErr := dispatchCapture(ctx, word, capture)
	if ctx.Err() != nil {
		return word.TaskID, ctx.Err()
	}
	if dispatchErr != nil {
		return word.TaskID, dispatchErr
	}
	if status == "ok" {
		return word.TaskID, w.saveCapturedAnswer(ctx, capture, answer)
	}
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if status == "failed" {
		return word.TaskID, w.DB.WithContext(writeCtx).Model(&models.SpecialDiagnosisCapture{}).
			Where("id = ? AND status = 'running' AND lease_token = ? AND lease_until > now()", capture.ID, capture.LeaseToken).
			Updates(map[string]any{"status": "failed", "capture_failure_reason": reason, "lease_token": nil, "lease_until": nil}).Error
	}
	if err := w.requeueCapture(writeCtx, capture); err != nil {
		return word.TaskID, err
	}
	wakeRetry(word.TaskID)
	return word.TaskID, nil
}

func (w *Worker) requeueCapture(ctx context.Context, capture models.SpecialDiagnosisCapture) error {
	return w.DB.WithContext(ctx).Model(&models.SpecialDiagnosisCapture{}).
		Where("id = ? AND status = 'running' AND lease_token = ? AND lease_until > now()", capture.ID, capture.LeaseToken).
		Updates(map[string]any{"status": gorm.Expr("CASE WHEN wait_until <= now() THEN 'timeout' ELSE 'queued' END"),
			"available_at": gorm.Expr("now() + interval '5 seconds'"), "lease_token": nil, "lease_until": nil}).Error
}

func (w *Worker) saveCapturedAnswer(ctx context.Context, capture models.SpecialDiagnosisCapture, answer json.RawMessage) error {
	ctx, cancel := context.WithDeadline(ctx, *capture.LeaseUntil)
	defer cancel()
	var err error
	for i := 0; i < 3 && ctx.Err() == nil; i++ {
		writeCtx, cancelWrite := context.WithTimeout(ctx, 7*time.Second)
		err = w.finishCapture(writeCtx, capture, answer)
		cancelWrite()
		if err == nil {
			return nil
		}
	}
	return errors.Join(err, ctx.Err())
}

func (w *Worker) finishCapture(ctx context.Context, capture models.SpecialDiagnosisCapture, answer json.RawMessage) error {
	return w.DB.WithContext(ctx).Model(&models.SpecialDiagnosisCapture{}).
		Where("id = ? AND status = 'running' AND lease_token = ? AND lease_until > now()", capture.ID, capture.LeaseToken).
		Updates(map[string]any{"status": "done", "answer": gorm.Expr("CAST(? AS jsonb)", string(answer)),
			"lease_token": nil, "lease_until": nil}).Error
}

func dispatchCapture(ctx context.Context, word models.SpecialDiagnosisWord, capture models.SpecialDiagnosisCapture) (json.RawMessage, string, string, error) {
	conn, err := frpc.NewClient("online")
	if err != nil {
		return nil, "", "", err
	}
	defer conn.Close()
	client := onlinepb.NewDeviceClient(conn)
	seen := make(map[string]bool)

	for i := 0; i < 8 && time.Now().Before(*capture.WaitUntil); i++ {
		discoverCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		device, err := client.GetIdleDevice(discoverCtx, &onlinepb.GetIdleDeviceRequest{})
		cancel()
		if err != nil {
			return nil, "", "", err
		}
		if !device.Available || device.DeviceCode == "" || seen[device.DeviceCode] {
			break
		}
		seen[device.DeviceCode] = true

		systemDevice, err := isSystemDevice(ctx, device.DeviceCode)
		if err != nil {
			return nil, "", "", err
		}
		if !systemDevice || !hasEligibleWindow(ctx, client, device.DeviceCode, capture.Platform) {
			continue
		}
		if !time.Now().Before(*capture.WaitUntil) {
			break
		}

		deadline := time.Now().Add(specialCaptureTimeout)
		if latest := capture.LeaseUntil.Add(-15 * time.Second); deadline.After(latest) {
			deadline = latest
		}
		if time.Until(deadline) <= 0 {
			break
		}
		payload, err := json.Marshal(map[string]any{
			"id": capture.ID, "keyword": word.Keyword, "platform": capture.Platform,
			"deadline": deadline.UnixMilli(), "start_before": capture.WaitUntil.UnixMilli(),
		})
		if err != nil {
			return nil, "", "", err
		}
		workCtx, cancel := context.WithDeadline(ctx, deadline.Add(5*time.Second))
		response, err := client.SendDeviceRequest(workCtx, &onlinepb.SendDeviceRequestRequest{
			DeviceCode: device.DeviceCode, Action: "run_special_diagnosis", Data: string(payload), TimeoutSeconds: int32((time.Until(deadline)+time.Second-1)/time.Second) + 2,
		})
		cancel()
		if err != nil {
			return nil, "", "", err
		}
		var reply struct {
			Status string          `json:"status"`
			Reason string          `json:"reason"`
			Answer json.RawMessage `json:"answer"`
		}
		if err := json.Unmarshal([]byte(response.Data), &reply); err != nil {
			return nil, "", "", err
		}

		switch reply.Status {
		case "ok":
			if len(reply.Answer) > 512*1024 {
				return nil, "failed", "平台回答超过可接收的大小", nil
			}
			content, err := answerContent(reply.Answer)
			if err != nil || strings.TrimSpace(content) == "" {
				return nil, "failed", "平台未返回可用回答", nil
			}
			return reply.Answer, "ok", "", nil
		case "invalid":
			return nil, "failed", "设备未接受本次采集请求", nil
		case "failed":
			switch reply.Reason {
			case "empty_answer":
				return nil, "failed", "平台未返回可用回答", nil
			case "device_error":
				return nil, "failed", "设备执行平台采集时出错", nil
			default:
				return nil, "failed", "设备未提供具体失败原因", nil
			}
		}
	}
	return nil, "busy", "", nil
}

func hasEligibleWindow(ctx context.Context, client onlinepb.DeviceClient, deviceCode, platform string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := client.SendDeviceRequest(ctx, &onlinepb.SendDeviceRequestRequest{
		DeviceCode: deviceCode, Action: "get_window_list", Data: "{}", TimeoutSeconds: 2,
	})
	if err != nil {
		return false
	}
	var list struct {
		Windows []struct {
			Type      string   `json:"type"`
			Status    string   `json:"status"`
			Accepts   bool     `json:"accept_special_diagnosis"`
			Platforms []string `json:"special_diagnosis_ready_platforms"`
		} `json:"windows"`
	}
	if err := json.Unmarshal([]byte(response.Data), &list); err != nil {
		return false
	}
	for _, window := range list.Windows {
		if window.Type != "ai" || window.Status != "idle" || !window.Accepts {
			continue
		}
		for _, name := range window.Platforms {
			if name == platform {
				return true
			}
		}
	}
	return false
}

func HasOnlineSystemDevice(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	codes, err := fit.RDB.HKeys(ctx, rediskeys.DeviceOnlineKey("online")).Result()
	if err != nil || len(codes) == 0 {
		return false, err
	}
	registrations, err := fit.RDB.HMGet(ctx, rediskeys.DeviceRegistryKey("online"), codes...).Result()
	if err != nil {
		return false, err
	}
	for _, raw := range registrations {
		if raw == nil {
			continue
		}
		value, ok := raw.(string)
		if !ok {
			return false, fmt.Errorf("unexpected device registration value: %T", raw)
		}
		system, err := systemDeviceRegistration(value)
		if err != nil || system {
			return system, err
		}
	}
	return false, nil
}

func isSystemDevice(ctx context.Context, code string) (bool, error) {
	registryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	raw, err := fit.RDB.HGet(registryCtx, rediskeys.DeviceRegistryKey("online"), code).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return systemDeviceRegistration(raw)
}

func systemDeviceRegistration(raw string) (bool, error) {
	var registration struct {
		Status uint8 `json:"s"`
		Type   uint8 `json:"dt"`
	}
	if err := json.Unmarshal([]byte(raw), &registration); err != nil {
		return false, fmt.Errorf("decode device registration: %w", err)
	}
	return registration.Status == 1 && registration.Type == 1, nil
}
