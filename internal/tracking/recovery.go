package tracking

import (
	"context"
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
	_ = mountReady
	_ = coordinateReady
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
