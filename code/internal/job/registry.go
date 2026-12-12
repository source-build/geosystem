package job

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu        sync.RWMutex
	callbacks map[string]Callback
}

func NewRegistry() *Registry {
	return &Registry{callbacks: make(map[string]Callback)}
}

func (r *Registry) Register(jobCode string, callback Callback) error {
	if jobCode == "" {
		return fmt.Errorf("job code is empty")
	}
	if callback == nil {
		return fmt.Errorf("job callback is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.callbacks[jobCode]; exists {
		return fmt.Errorf("job %q is already registered", jobCode)
	}
	r.callbacks[jobCode] = callback
	return nil
}

func (r *Registry) get(jobCode string) (Callback, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	callback, ok := r.callbacks[jobCode]
	return callback, ok
}
