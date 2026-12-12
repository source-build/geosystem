package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/source-build/go-fit/flog"
	"go.etcd.io/etcd/api/v3/v3rpc/rpctypes"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/lock"
)

type Runtime struct {
	client       *clientv3.Client
	namespace    string
	serviceCode  string
	configKey    string
	eventPrefix  string
	runNowPrefix string
	loader       SnapshotLoader
	registry     *Registry
	manager      *Manager

	mu              sync.Mutex
	appliedRevision int64
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
}

func NewRuntime(client *clientv3.Client, namespace, serviceCode string, registry *Registry, manager *Manager, loader SnapshotLoader) *Runtime {
	if registry == nil {
		registry = NewRegistry()
	}
	return &Runtime{
		client:       client,
		namespace:    namespace,
		serviceCode:  serviceCode,
		configKey:    ServiceSnapshotKey(namespace, serviceCode),
		eventPrefix:  ServiceEventPrefix(namespace, serviceCode),
		runNowPrefix: ServiceRunNowPrefix(namespace, serviceCode),
		loader:       loader,
		registry:     registry,
		manager:      manager,
	}
}

func (r *Runtime) Start(ctx context.Context) error {
	if r.client == nil {
		return fmt.Errorf("etcd client is nil")
	}
	if r.loader == nil {
		return fmt.Errorf("job snapshot loader is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	r.ctx, r.cancel = context.WithCancel(ctx)
	if r.manager == nil {
		r.manager = NewManager(r.ctx)
	}

	watchChan := r.newWatch()
	snapshot, err := r.loader(r.ctx)
	if err != nil {
		r.cancel()
		return fmt.Errorf("load initial job configuration failed: %w", err)
	}
	if err = r.apply(0, snapshot); err != nil {
		r.cancel()
		return fmt.Errorf("apply initial job configuration failed: %w", err)
	}

	r.manager.Start()
	r.wg.Add(1)
	go r.watch(watchChan)
	return nil
}

func (r *Runtime) Stop() {
	if r.cancel != nil {
		r.cancel()
	}
	if r.manager == nil {
		return
	}
	r.manager.Stop()
	r.wg.Wait()
	r.manager.Clear()
}

func (r *Runtime) sync(ctx context.Context, revision int64) error {
	snapshot, err := r.loader(ctx)
	if err != nil {
		return fmt.Errorf("load job configuration from system rpc failed: %w", err)
	}
	return r.apply(revision, snapshot)
}

func (r *Runtime) syncWithRetry(ctx context.Context, revision int64) error {
	backoff := time.Second
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := r.sync(ctx, revision); err == nil {
			return nil
		} else if ctx.Err() != nil {
			return ctx.Err()
		} else {
			flog.Error("reload job configuration failed", zap.Error(err))
		}
		if !sleepContext(ctx, backoff) {
			return ctx.Err()
		}
		backoff = nextBackoff(backoff)
	}
}

func (r *Runtime) watch(watchChan clientv3.WatchChan) {
	defer r.wg.Done()
	backoff := time.Second

	for {
		if r.ctx.Err() != nil {
			return
		}
		if watchChan == nil {
			watchChan = r.newWatch()
		}

		response, ok := <-watchChan
		if r.ctx.Err() != nil {
			return
		}
		if !ok {
			r.resetRevision()
			if err := r.syncWithRetry(r.ctx, 0); err != nil {
				return
			}
			if !sleepContext(r.ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			watchChan = nil
			continue
		}
		if response.Err() != nil {
			if errors.Is(response.Err(), rpctypes.ErrCompacted) {
				r.resetRevision()
				if err := r.syncWithRetry(r.ctx, 0); err != nil {
					return
				}
				backoff = time.Second
				watchChan = nil
				continue
			}

			flog.Error("watch system job event failed", zap.Error(response.Err()))
			r.resetRevision()
			if err := r.syncWithRetry(r.ctx, 0); err != nil {
				return
			}
			if !sleepContext(r.ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			watchChan = nil
			continue
		}

		backoff = time.Second
		hasConfigNotification := false
		for _, event := range response.Events {
			if string(event.Kv.Key) == r.configKey {
				if r.isConfigEvent(event) {
					hasConfigNotification = true
				}
				continue
			}
			if event.Type != clientv3.EventTypePut || !strings.HasPrefix(string(event.Kv.Key), r.runNowPrefix) {
				continue
			}
			r.handleRunNowEvent(event)
		}

		if hasConfigNotification {
			if err := r.syncWithRetry(r.ctx, response.Header.Revision); err != nil {
				return
			}
		}
		r.updateRevision(response.Header.Revision)
	}
}

func (r *Runtime) isConfigEvent(event *clientv3.Event) bool {
	if event.Type == clientv3.EventTypeDelete {
		return true
	}

	var notification Event
	if err := json.Unmarshal(event.Kv.Value, &notification); err != nil {
		return true
	}
	if notification.Type == "" || notification.Type == EventTypeConfigChanged {
		return notification.ServiceCode == "" || notification.ServiceCode == r.serviceCode
	}
	flog.Warn("ignore invalid system job config event", zap.String("event_type", notification.Type))
	return false
}

func (r *Runtime) handleRunNowEvent(event *clientv3.Event) {
	var command Event
	if err := json.Unmarshal(event.Kv.Value, &command); err != nil {
		flog.Error("decode system job run event failed", zap.Error(err))
		return
	}
	if command.SchemaVersion != 1 || command.Type != EventTypeRunNow || command.ExecutionID == "" || command.JobCode == "" || command.ServiceCode != r.serviceCode {
		flog.Warn("ignore invalid system job run event",
			zap.String("execution_id", command.ExecutionID),
			zap.String("service_code", command.ServiceCode),
			zap.String("job_code", command.JobCode),
		)
		return
	}

	go r.runNow(command)
}

func (r *Runtime) runNow(command Event) {
	if r.ctx.Err() != nil {
		return
	}

	distributedLock := lock.NewDCSLock(r.client).SetMaxHoldTime(3 * time.Hour)
	acquired, err := distributedLock.TryLock(r.ctx, "scheduler_run_"+command.ExecutionID)
	if err != nil {
		if r.ctx.Err() == nil {
			flog.Error("acquire system job run lock failed",
				zap.String("execution_id", command.ExecutionID),
				zap.String("job_code", command.JobCode),
				zap.Error(err),
			)
		}
		return
	}
	if !acquired {
		flog.Debug("system job run skipped", zap.String("execution_id", command.ExecutionID), zap.String("job_code", command.JobCode), zap.String("skip_reason", "execution_claimed"))
		return
	}
	defer func() {
		if err := distributedLock.Unlock(); err != nil && r.ctx.Err() == nil {
			flog.Error("release system job run lock failed", zap.String("execution_id", command.ExecutionID), zap.Error(err))
		}
	}()

	if err = r.manager.RunNow(command.JobCode); err != nil {
		if errors.Is(err, ErrJobRunning) {
			flog.Debug("system job run skipped", zap.String("execution_id", command.ExecutionID), zap.String("job_code", command.JobCode), zap.String("skip_reason", "local_job_running"))
			return
		}
		if r.ctx.Err() == nil {
			flog.Warn("system job run failed", zap.String("execution_id", command.ExecutionID), zap.String("job_code", command.JobCode), zap.Error(err))
		}
	}
}

func (r *Runtime) newWatch() clientv3.WatchChan {
	watchRevision := r.nextRevision()
	options := []clientv3.OpOption{clientv3.WithPrefix()}
	if watchRevision > 0 {
		options = append(options, clientv3.WithRev(watchRevision))
	}
	return r.client.Watch(r.ctx, r.eventPrefix, options...)
}

func (r *Runtime) apply(revision int64, snapshot Snapshot) error {
	if snapshot.ServiceCode != "" && snapshot.ServiceCode != r.serviceCode {
		return fmt.Errorf("job snapshot service code %q does not match %q", snapshot.ServiceCode, r.serviceCode)
	}
	if snapshot.ServiceCode == "" {
		snapshot.ServiceCode = r.serviceCode
	}
	if snapshot.Tasks == nil {
		snapshot.Tasks = []TaskConfig{}
	}

	r.mu.Lock()
	if revision > 0 && revision <= r.appliedRevision {
		r.mu.Unlock()
		return nil
	}
	r.mu.Unlock()

	if err := r.manager.Reconcile(snapshot, r.registry); err != nil {
		return err
	}
	if revision > 0 {
		r.mu.Lock()
		if revision > r.appliedRevision {
			r.appliedRevision = revision
		}
		r.mu.Unlock()
	}
	return nil
}

func (r *Runtime) nextRevision() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.appliedRevision <= 0 {
		return 0
	}
	return r.appliedRevision + 1
}

func (r *Runtime) updateRevision(revision int64) {
	r.mu.Lock()
	if revision > r.appliedRevision {
		r.appliedRevision = revision
	}
	r.mu.Unlock()
}

func (r *Runtime) resetRevision() {
	r.mu.Lock()
	r.appliedRevision = 0
	r.mu.Unlock()
}

func sleepContext(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextBackoff(current time.Duration) time.Duration {
	if current >= 30*time.Second {
		return 30 * time.Second
	}
	return current * 2
}
