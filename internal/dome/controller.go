package dome

import (
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type State struct {
	Azimuth     float64   `json:"azimuth"`
	Mode        string    `json:"mode"`
	Shutter     string    `json:"shutter"`
	Latched     bool      `json:"latched"`
	Owner       string    `json:"owner"`
	Revision    string    `json:"revision"`
	MotionToken string    `json:"motion_token"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Controller struct {
	mu      sync.RWMutex
	clock   *model.RevisionClock
	state   State
	history []State
}

func NewController() *Controller {
	clock := model.NewRevisionClock("dome")
	state := State{Mode: "manual", Shutter: "closed", Latched: true, Revision: clock.Next(), UpdatedAt: time.Now().UTC()}
	return &Controller{clock: clock, state: state, history: []State{state}}
}

func (controller *Controller) State() State {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.state
}

func (controller *Controller) History() []State {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return append([]State(nil), controller.history...)
}

func (controller *Controller) update(mutator func(*State)) State {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	mutator(&controller.state)
	controller.state.Revision = controller.clock.Next()
	controller.state.UpdatedAt = time.Now().UTC()
	controller.history = append(controller.history, controller.state)
	return controller.state
}
