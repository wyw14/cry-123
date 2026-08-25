package tracking

import (
	"errors"
	"time"
)

func (manager *Manager) Cancel(sessionID string, reason string) (Session, error) {
	manager.mu.RLock()
	_, exists := manager.sessions[sessionID]
	manager.mu.RUnlock()
	if !exists {
		return Session{}, errors.New("tracking session not found")
	}
	manager.guider.Stop(sessionID)
	manager.mu.Lock()
	session := manager.sessions[sessionID]
	session.State = "cancelled"
	session.Reason = reason
	session.UpdatedAt = time.Now().UTC()
	manager.sessions[sessionID] = session
	if manager.current == sessionID {
		manager.current = ""
	}
	manager.mu.Unlock()
	return session, nil
}

func (manager *Manager) Complete(sessionID string) (Session, error) {
	manager.guider.Stop(sessionID)
	manager.mu.Lock()
	defer manager.mu.Unlock()
	session, ok := manager.sessions[sessionID]
	if !ok {
		return Session{}, errors.New("tracking session not found")
	}
	session.State = "completed"
	session.UpdatedAt = time.Now().UTC()
	manager.sessions[sessionID] = session
	if manager.current == sessionID {
		manager.current = ""
	}
	return session, nil
}
