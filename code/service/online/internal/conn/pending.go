package conn

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/onlinepub"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

type pendingEntry struct {
	ch       chan json.RawMessage
	deadline time.Time
}

const defaultTimeout = 20 * time.Second

var deviceRequestChannel = ""

var (
	pendingMu sync.RWMutex

	pendingRequests   = make(map[string]*pendingEntry)
	forwardedRequests = make(map[string]time.Time)

	notifyCleanup = make(chan struct{}, 1)
)

func init() {
	go cleanupPendingRequests()
}

func cleanupPendingRequests() {
	var timer *time.Timer
	var timerCh <-chan time.Time

	for {
		select {
		case <-timerCh:
		case <-notifyCleanup:
		}

		pendingMu.Lock()
		now := time.Now()

		for id, entry := range pendingRequests {
			if now.After(entry.deadline) {
				close(entry.ch)
				delete(pendingRequests, id)
			}
		}
		for id, deadline := range forwardedRequests {
			if now.After(deadline) {
				delete(forwardedRequests, id)
			}
		}

		hasPending := len(pendingRequests) > 0 || len(forwardedRequests) > 0
		pendingMu.Unlock()

		if timer != nil {
			timer.Stop()
			timer = nil
			timerCh = nil
		}

		if hasPending {
			timer = time.NewTimer(30 * time.Second)
			timerCh = timer.C
		}
	}
}

func wakeCleanup() {
	select {
	case notifyCleanup <- struct{}{}:
	default:
	}
}

func SendToDeviceAndWait(deviceCode string, action MessageAction, data interface{}, timeout ...time.Duration) (json.RawMessage, error) {
	if deviceRequestChannel == "" {
		deviceRequestChannel = onlinepub.DeviceRequestChannel()
	}

	t := defaultTimeout
	if len(timeout) > 0 {
		t = timeout[0]
	}

	requestID := uuidutil.GenerateShort22()
	deadline := time.Now().Add(t)

	ch := make(chan json.RawMessage, 1)
	pendingMu.Lock()
	pendingRequests[requestID] = &pendingEntry{ch: ch, deadline: deadline}
	pendingMu.Unlock()
	wakeCleanup()

	defer func() {
		pendingMu.Lock()
		delete(pendingRequests, requestID)
		pendingMu.Unlock()
	}()

	err := GetServer().SendToDevice(deviceCode, action, map[string]interface{}{
		"requestId": requestID,
		"data":      data,
	})
	if err != nil {
		reqMsg := map[string]interface{}{
			"requestId":  requestID,
			"deviceCode": deviceCode,
			"action":     action,
			"data":       data,
		}
		jsonData, _ := json.Marshal(reqMsg)
		if err = fit.RDB.Publish(context.Background(), deviceRequestChannel, string(jsonData)).Err(); err != nil {
			return nil, err
		}
	}

	timer := time.NewTimer(t)
	defer timer.Stop()

	select {
	case resp, ok := <-ch:
		if !ok {
			return nil, context.DeadlineExceeded
		}
		return resp, nil
	case <-timer.C:
		return nil, context.DeadlineExceeded
	}
}

func ResolvePendingRequest(requestID string, data json.RawMessage) {
	pendingMu.RLock()
	entry, ok := pendingRequests[requestID]
	pendingMu.RUnlock()

	if ok {
		select {
		case entry.ch <- data:
		default:
		}
	}
}

func AddForwardedRequest(requestID string) {
	pendingMu.Lock()
	forwardedRequests[requestID] = time.Now().Add(30 * time.Second)
	pendingMu.Unlock()
	wakeCleanup()
}

func IsForwardedRequest(requestID string) bool {
	pendingMu.RLock()
	_, ok := forwardedRequests[requestID]
	pendingMu.RUnlock()
	return ok
}

func RemoveForwardedRequest(requestID string) {
	pendingMu.Lock()
	delete(forwardedRequests, requestID)
	pendingMu.Unlock()
}

var deviceChannel = ""

func SendToDeviceOnly(deviceCode string, action MessageAction, data interface{}) error {
	if deviceChannel == "" {
		deviceChannel = onlinepub.DeviceChannel()
	}

	err := GetServer().SendToDevice(deviceCode, action, data)
	if err == nil {
		return nil
	}

	notifyMsg := map[string]interface{}{
		"ownerId": deviceCode,
		"action":  action,
		"data":    data,
	}
	jsonData, _ := json.Marshal(notifyMsg)
	return fit.RDB.Publish(context.Background(), deviceChannel, string(jsonData)).Err()
}
