package safing

import "sync"

type Barrier struct {
	mu       sync.RWMutex
	required map[string]bool
	failed   map[string]string
}

func NewBarrier(steps ...string) *Barrier {
	required := make(map[string]bool, len(steps))
	for _, step := range steps {
		required[step] = false
	}
	return &Barrier{required: required, failed: map[string]string{}}
}

func (barrier *Barrier) Complete(step string) {
	barrier.mu.Lock()
	if _, exists := barrier.required[step]; exists {
		barrier.required[step] = true
	}
	delete(barrier.failed, step)
	barrier.mu.Unlock()
}

func (barrier *Barrier) Fail(step string, message string) {
	barrier.mu.Lock()
	barrier.required[step] = false
	barrier.failed[step] = message
	barrier.mu.Unlock()
}

func (barrier *Barrier) Done() bool {
	barrier.mu.RLock()
	defer barrier.mu.RUnlock()
	if len(barrier.failed) > 0 {
		return false
	}
	for _, complete := range barrier.required {
		if !complete {
			return false
		}
	}
	return true
}

func (barrier *Barrier) Failures() map[string]string {
	barrier.mu.RLock()
	defer barrier.mu.RUnlock()
	result := make(map[string]string, len(barrier.failed))
	for key, value := range barrier.failed {
		result[key] = value
	}
	return result
}
