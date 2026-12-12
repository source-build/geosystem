package specialdiagnosis

import (
	"context"
	"errors"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"sync"
	"time"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

const recoveryInterval = 5 * time.Minute

var workNotifications = newTaskWakeQueue(1)

func NotifyWork(taskID uint) {
	if taskID != 0 {
		workNotifications.push(taskID)
	}
}

type taskWakeQueue struct {
	mu       sync.Mutex
	ready    chan struct{}
	tasks    []uint
	pending  map[uint]int
	parallel int
}

func newTaskWakeQueue(parallel int) *taskWakeQueue {
	return &taskWakeQueue{ready: make(chan struct{}, 1), pending: make(map[uint]int), parallel: parallel}
}

func (q *taskWakeQueue) push(taskID uint) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending[taskID] == 0 {
		q.tasks = append(q.tasks, taskID)
	}
	q.pending[taskID] = q.parallel
	q.notify()
}

func (q *taskWakeQueue) take() (uint, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.tasks) == 0 {
		return 0, false
	}
	taskID := q.tasks[0]
	q.tasks = q.tasks[1:]
	if q.pending[taskID] == 1 {
		delete(q.pending, taskID)
	} else {
		q.pending[taskID]--
		q.tasks = append(q.tasks, taskID)
	}
	if len(q.tasks) > 0 {
		q.notify()
	} else {
		q.tasks = nil
	}
	return taskID, true
}

func (q *taskWakeQueue) notify() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func taskCondition(column string, taskID uint) string {
	if taskID == 0 {
		return ""
	}
	return " AND " + column + " = " + strconv.FormatUint(uint64(taskID), 10)
}

func captureTaskCondition(taskID uint) string {
	if taskID == 0 {
		return ""
	}
	return " AND c.word_id IN (SELECT id FROM " + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + " WHERE deleted_at IS NULL" + taskCondition("task_id", taskID) + ")"
}

func (w *Worker) Start() func() {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	w.modelPools = &orderModels{active: make(map[string]*orderModelPool)}
	var modelRetries sync.Map

	funding := newTaskWakeQueue(2)
	settlement := newTaskWakeQueue(2)
	collection := newTaskWakeQueue(8)
	reports := newTaskWakeQueue(1)
	analysis := newTaskWakeQueue(8)
	coordinator := newTaskWakeQueue(1)

	schedule := func(queue *taskWakeQueue, taskID uint, delay time.Duration) {
		time.AfterFunc(delay, func() {
			if ctx.Err() == nil {
				queue.push(taskID)
			}
		})
	}

	retryModelWork := func(taskID uint) {
		if _, pending := modelRetries.LoadOrStore(taskID, struct{}{}); pending {
			return
		}
		time.AfterFunc(10*time.Second, func() {
			modelRetries.Delete(taskID)
			if ctx.Err() == nil {
				analysis.push(taskID)
				reports.push(taskID)
			}
		})
	}

	launch := func(work func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	}

	wake := func(taskID uint) {
		funding.push(taskID)
		coordinator.push(taskID)
	}

	launch(func() { consumeWorkNotifications(ctx, wake) })
	launch(func() {
		wake(0)
		schedule(coordinator, 0, platformBatchWait)
		ticker := time.NewTicker(recoveryInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				wake(0)
			}
		}
	})
	launch(func() {
		for ctx.Err() == nil {
			select {
			case <-ctx.Done():
				return
			case <-coordinator.ready:
				taskID, ok := coordinator.take()
				if !ok {
					continue
				}
				logWorkError(ctx, w.failCapturesWithoutDevices(ctx, taskID))
				logWorkError(ctx, w.reconcile(ctx, taskID))
				logWorkError(ctx, w.admitWaitingWords(ctx, taskID, func(admittedTaskID uint) {
					schedule(coordinator, admittedTaskID, 30*time.Minute)
				}))
				collection.push(taskID)
				if taskID == 0 {
					ids, err := w.pendingModelTasks(ctx)
					logWorkError(ctx, err)
					for _, id := range ids {
						analysis.push(id)
						reports.push(id)
					}
					w.releaseFinishedModelPools(ctx)
				} else {
					analysis.push(taskID)
					reports.push(taskID)
					w.releaseFinishedModelPool(ctx, taskID)
				}
				settlement.push(taskID)
			}
		}
	})

	drain := func(queue *taskWakeQueue, workers, batch int, run func(context.Context, uint) (uint, error), after func(uint)) {
		for i := 0; i < workers; i++ {
			launch(func() { drainWork(ctx, queue, batch, run, after) })
		}
	}

	drain(funding, 2, 32, func(ctx context.Context, taskID uint) (uint, error) {
		return w.fundNext(ctx, taskID, func(retryTaskID uint) { schedule(funding, retryTaskID, 5*time.Second) })
	}, coordinator.push)

	drain(settlement, 2, 32, func(ctx context.Context, taskID uint) (uint, error) {
		return w.settleNext(ctx, taskID, func(retryTaskID uint) { schedule(settlement, retryTaskID, 20*time.Second) })
	}, nil)

	drain(collection, 8, 1, func(ctx context.Context, taskID uint) (uint, error) {
		return w.collectNext(ctx, taskID, func(retryTaskID uint) { schedule(collection, retryTaskID, 5*time.Second) })
	}, func(taskID uint) {
		coordinator.push(taskID)
		schedule(analysis, taskID, platformBatchWait)
	})

	drain(analysis, 8, 1, func(ctx context.Context, taskID uint) (uint, error) {
		processed, err := w.analyzePlatformBatch(ctx, taskID, func(retryTaskID uint) {
			schedule(analysis, retryTaskID, platformBatchRetry)
		})
		if errors.Is(err, errModelPoolBusy) {
			retryModelWork(taskID)
			return 0, nil
		}
		return processed, err
	}, func(taskID uint) {
		coordinator.push(taskID)
	})

	drain(reports, 4, 1, func(ctx context.Context, taskID uint) (uint, error) {
		processed, err := w.reportNext(ctx, taskID, func(retryTaskID uint, delay time.Duration) {
			schedule(reports, retryTaskID, delay)
		})
		if errors.Is(err, errModelPoolBusy) {
			retryModelWork(taskID)
			return 0, nil
		}
		return processed, err
	}, func(taskID uint) {
		reports.push(taskID)
		analysis.push(taskID)
		settlement.push(taskID)
		w.releaseFinishedModelPool(ctx, taskID)
	})

	return func() {
		cancel()
		wg.Wait()
	}
}

func drainWork(ctx context.Context, queue *taskWakeQueue, batch int, run func(context.Context, uint) (uint, error), after func(uint)) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-queue.ready:
		}

		taskID, ok := queue.take()
		if !ok {
			continue
		}
		var completedTasks map[uint]struct{}
		for i := 0; i < batch && ctx.Err() == nil; i++ {
			processedTaskID, err := run(ctx, taskID)
			if processedTaskID != 0 && after != nil {
				if completedTasks == nil {
					completedTasks = make(map[uint]struct{})
				}
				completedTasks[processedTaskID] = struct{}{}
			}
			logWorkError(ctx, err)
			if err != nil || processedTaskID == 0 {
				break
			}
			if i == batch-1 {
				queue.push(taskID)
			}
		}
		if ctx.Err() == nil {
			for completedTaskID := range completedTasks {
				after(completedTaskID)
			}
		}
	}
}

func logWorkError(ctx context.Context, err error) {
	if err != nil && ctx.Err() == nil {
		flog.Error("[special-diagnosis] background operation failed", zap.Error(err))
	}
}
