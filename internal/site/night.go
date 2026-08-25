package site

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Night struct {
	ID         string    `json:"id"`
	Generation int64     `json:"generation"`
	State      string    `json:"state"`
	StartedAt  time.Time `json:"started_at"`
	ClosedAt   time.Time `json:"closed_at,omitempty"`
}

type NightManager struct {
	mu         sync.RWMutex
	generation int64
	current    Night
}

func NewNightManager() *NightManager {
	return &NightManager{current: Night{State: "idle"}}
}

func (manager *NightManager) Start() Night {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.generation++
	manager.current = Night{
		ID:         uuid.NewString(),
		Generation: manager.generation,
		State:      "running",
		StartedAt:  time.Now().UTC(),
	}
	return manager.current
}

func (manager *NightManager) Close() Night {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.current.State == "running" {
		manager.current.State = "closed"
		manager.current.ClosedAt = time.Now().UTC()
	}
	return manager.current
}

func (manager *NightManager) Current() Night {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.current
}

func (manager *NightManager) Generation() int64 {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.generation
}
