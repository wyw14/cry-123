package tracking

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
)

type Session struct {
	ID               string         `json:"id"`
	Target           string         `json:"target"`
	State            string         `json:"state"`
	MotionGeneration int64          `json:"motion_generation"`
	Pointing         model.Pointing `json:"pointing"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	Reason           string         `json:"reason,omitempty"`
}

type Manager struct {
	mu       sync.RWMutex
	mount    *mount.Controller
	guider   *guider.Worker
	sessions map[string]Session
	current  string
}

func NewManager(controller *mount.Controller, worker *guider.Worker) *Manager {
	return &Manager{mount: controller, guider: worker, sessions: map[string]Session{}}
}

func (manager *Manager) Start(ctx context.Context, target string, pointing model.Pointing) (Session, error) {
	if target == "" || pointing.Revision == "" {
		return Session{}, errors.New("target and pointing revision are required")
	}
	session := Session{ID: uuid.NewString(), Target: target, State: "slewing", Pointing: pointing, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	direction := model.ShortestDirection(manager.mount.State().Azimuth, pointing.Azimuth)
	command, err := manager.mount.Slew(pointing, session.ID, direction)
	if err != nil {
		return Session{}, err
	}
	session.MotionGeneration = command.Generation
	manager.mu.Lock()
	manager.sessions[session.ID] = session
	manager.current = session.ID
	manager.mu.Unlock()
	if err := manager.guider.Start(ctx, session.ID, command.Generation); err != nil {
		manager.fail(session.ID, err.Error())
		return Session{}, err
	}
	return session, nil
}

func (manager *Manager) fail(sessionID string, reason string) {
	manager.mu.Lock()
	session := manager.sessions[sessionID]
	session.State = "failed"
	session.Reason = reason
	session.UpdatedAt = time.Now().UTC()
	manager.sessions[sessionID] = session
	manager.mu.Unlock()
}

func (manager *Manager) Current() (Session, bool) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	session, ok := manager.sessions[manager.current]
	return session, ok
}

func (manager *Manager) Get(sessionID string) (Session, bool) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	session, ok := manager.sessions[sessionID]
	return session, ok
}

func (manager *Manager) List() []Session {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	result := make([]Session, 0, len(manager.sessions))
	for _, session := range manager.sessions {
		result = append(result, session)
	}
	return result
}
