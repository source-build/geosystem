package job

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

var standardCronParser = cron.NewParser(
	cron.Minute |
		cron.Hour |
		cron.Dom |
		cron.Month |
		cron.Dow,
)

var (
	ErrManagerStopped = errors.New("job manager is stopped")
	ErrJobNotFound    = errors.New("scheduled job not found")
	ErrJobRunning     = errors.New("scheduled job is already running")
)

type scheduledJob struct {
	config     TaskConfig
	entryID    cron.EntryID
	generation uint64
	callback   Callback
	running    bool
}

type Manager struct {
	cron    *cron.Cron
	ctx     context.Context
	mu      sync.Mutex
	jobs    map[string]*scheduledJob
	started bool
}

func NewManager(ctx context.Context) *Manager {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Manager{
		cron: cron.New(cron.WithParser(standardCronParser)),
		ctx:  ctx,
		jobs: make(map[string]*scheduledJob),
	}
}

func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		return
	}
	m.started = true
	m.cron.Start()
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.started {
		return
	}
	m.started = false
	m.cron.Stop()
}

func (m *Manager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = false
	m.cron.Stop()
	for jobCode, scheduled := range m.jobs {
		m.cron.Remove(scheduled.entryID)
		delete(m.jobs, jobCode)
	}
}

func (m *Manager) Reconcile(snapshot Snapshot, registry *Registry) error {
	desired := make(map[string]TaskConfig)
	callbacks := make(map[string]Callback)
	invalid := make(map[string]bool)

	for _, task := range snapshot.Tasks {
		if !task.Enabled {
			continue
		}
		callback, ok := registry.get(task.JobCode)
		if !ok {
			flog.Warn("configured job callback is not registered", zap.String("job_code", task.JobCode))
			continue
		}
		if _, err := standardCronParser.Parse(task.CronSpec); err != nil {
			invalid[task.JobCode] = true
			flog.Error("configured job cron spec is invalid", zap.String("job_code", task.JobCode), zap.Error(err))
			continue
		}
		desired[task.JobCode] = task
		callbacks[task.JobCode] = callback
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for jobCode, scheduled := range m.jobs {
		task, ok := desired[jobCode]
		if !ok {
			if invalid[jobCode] {
				continue
			}
			m.cron.Remove(scheduled.entryID)
			delete(m.jobs, jobCode)
			continue
		}

		if scheduled.config.CronSpec == task.CronSpec {
			scheduled.config = task
			continue
		}

		generation := scheduled.generation + 1
		entryID, err := m.addLocked(task, generation, callbacks[jobCode])
		if err != nil {
			return fmt.Errorf("replace job %q failed: %w", jobCode, err)
		}
		m.cron.Remove(scheduled.entryID)
		m.jobs[jobCode] = &scheduledJob{
			config:     task,
			entryID:    entryID,
			generation: generation,
			callback:   callbacks[jobCode],
		}
	}

	for jobCode, task := range desired {
		if _, exists := m.jobs[jobCode]; exists {
			continue
		}
		entryID, err := m.addLocked(task, 1, callbacks[jobCode])
		if err != nil {
			return fmt.Errorf("add job %q failed: %w", jobCode, err)
		}
		m.jobs[jobCode] = &scheduledJob{
			config:     task,
			entryID:    entryID,
			generation: 1,
			callback:   callbacks[jobCode],
		}
	}
	return nil
}

func (m *Manager) RunNow(jobCode string) error {
	m.mu.Lock()
	if !m.started {
		m.mu.Unlock()
		return ErrManagerStopped
	}
	scheduled, ok := m.jobs[jobCode]
	if !ok || !scheduled.config.Enabled {
		m.mu.Unlock()
		return ErrJobNotFound
	}
	if scheduled.running {
		m.mu.Unlock()
		return ErrJobRunning
	}
	scheduled.running = true
	generation := scheduled.generation
	callback := scheduled.callback
	ctx := m.ctx
	m.mu.Unlock()

	m.execute(jobCode, generation, callback, ctx)
	return nil
}

func (m *Manager) addLocked(task TaskConfig, generation uint64, callback Callback) (cron.EntryID, error) {
	return m.cron.AddFunc(task.CronSpec, func() {
		m.run(task.JobCode, generation, callback)
	})
}

func (m *Manager) run(jobCode string, generation uint64, callback Callback) {
	m.mu.Lock()
	scheduled, ok := m.jobs[jobCode]
	if !ok || !m.started || scheduled.generation != generation || !scheduled.config.Enabled || scheduled.running {
		m.mu.Unlock()
		return
	}
	scheduled.running = true
	ctx := m.ctx
	m.mu.Unlock()

	m.execute(jobCode, generation, callback, ctx)
}

func (m *Manager) execute(jobCode string, generation uint64, callback Callback, ctx context.Context) {
	err := callback(ctx)

	m.mu.Lock()
	if current, ok := m.jobs[jobCode]; ok && current.generation == generation {
		current.running = false
	}
	m.mu.Unlock()
	if err != nil {
		flog.Error("scheduled job callback failed", zap.String("job_code", jobCode), zap.Error(err))
	}
}
