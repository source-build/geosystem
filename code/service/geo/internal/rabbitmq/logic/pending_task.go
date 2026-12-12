package logic

import (
	"encoding/json"
	"sync"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

type pendingTaskEntry struct {
	ch chan json.RawMessage
}

var (
	pendingTaskMu  sync.RWMutex
	pendingTaskMap = make(map[uint]*pendingTaskEntry)
)

func RegisterPendingTask(taskID uint) chan json.RawMessage {
	ch := make(chan json.RawMessage, 16)
	pendingTaskMu.Lock()
	pendingTaskMap[taskID] = &pendingTaskEntry{ch: ch}
	pendingTaskMu.Unlock()
	return ch
}

func ResolvePendingTask(taskID uint, data json.RawMessage) bool {
	pendingTaskMu.RLock()
	entry, ok := pendingTaskMap[taskID]
	pendingTaskMu.RUnlock()

	if !ok {
		return false
	}

	select {
	case entry.ch <- data:
	default:
		flog.Warn("pending task channel full, dropping callback", zap.Uint("taskId", taskID))
	}
	return true
}

func RemovePendingTask(taskID uint) {
	pendingTaskMu.Lock()
	delete(pendingTaskMap, taskID)
	pendingTaskMu.Unlock()
}
