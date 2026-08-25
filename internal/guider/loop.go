package guider

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/mount"
)

type Worker struct {
	mu          sync.RWMutex
	controller  *mount.Controller
	cancel      map[string]context.CancelFunc
	done        map[string]chan struct{}
	corrections map[string]int
	interval    time.Duration
}

func NewWorker(controller *mount.Controller, interval time.Duration) *Worker {
	return &Worker{controller: controller, cancel: map[string]context.CancelFunc{}, done: map[string]chan struct{}{}, corrections: map[string]int{}, interval: interval}
}

func (worker *Worker) Start(parent context.Context, sessionID string, generation int64) error {
	worker.mu.Lock()
	if _, exists := worker.cancel[sessionID]; exists {
		worker.mu.Unlock()
		return errors.New("guider session already active")
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	worker.cancel[sessionID] = cancel
	worker.done[sessionID] = done
	worker.mu.Unlock()
	go worker.run(ctx, sessionID, generation, done)
	return nil
}

func (worker *Worker) run(ctx context.Context, sessionID string, generation int64, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(worker.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			correction := mount.NewCorrection(sessionID, generation, 0.01, -0.005)
			if worker.controller.Correct(correction) == nil {
				worker.mu.Lock()
				worker.corrections[sessionID]++
				worker.mu.Unlock()
			}
		}
	}
}

func (worker *Worker) Stop(sessionID string) bool {
	worker.mu.RLock()
	cancel := worker.cancel[sessionID]
	done := worker.done[sessionID]
	worker.mu.RUnlock()
	if cancel == nil {
		return false
	}
	cancel()
	<-done
	worker.mu.Lock()
	delete(worker.cancel, sessionID)
	delete(worker.done, sessionID)
	worker.mu.Unlock()
	return true
}

func (worker *Worker) Active(sessionID string) bool {
	worker.mu.RLock()
	defer worker.mu.RUnlock()
	_, active := worker.cancel[sessionID]
	return active
}

func (worker *Worker) CorrectionCount(sessionID string) int {
	worker.mu.RLock()
	defer worker.mu.RUnlock()
	return worker.corrections[sessionID]
}
