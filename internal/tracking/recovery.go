package tracking

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-123/internal/model"
)

type RecoveryController struct {
	mu      sync.Mutex
	manager *Manager
	started []string
}

func NewRecoveryController(manager *Manager) *RecoveryController {
	return &RecoveryController{manager: manager}
}

func (controller *RecoveryController) Restore(ctx context.Context, target string, pointing model.Pointing, mountReady bool, coordinateReady bool) (Session, error) {
	if !mountReady {
		return Session{}, errors.New("mount reference not restored")
	}
	if !coordinateReady {
		return Session{}, errors.New("coordinate revision not restored")
	}
	session, err := controller.manager.Start(ctx, target, pointing)
	if err != nil {
		return Session{}, err
	}
	controller.mu.Lock()
	controller.started = append(controller.started, session.ID)
	controller.mu.Unlock()
	return session, nil
}

func (controller *RecoveryController) Started() []string {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return append([]string(nil), controller.started...)
}
