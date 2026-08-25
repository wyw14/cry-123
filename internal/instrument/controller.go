package instrument

import (
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/resource"
)

type State struct {
	ID            string             `json:"id"`
	Port          string             `json:"port"`
	Instrument    string             `json:"instrument"`
	Stage         string             `json:"stage"`
	Generation    int64              `json:"generation"`
	Lease         resource.Lease     `json:"lease"`
	Clearance     resource.Clearance `json:"clearance"`
	LastUpdatedAt time.Time          `json:"last_updated_at"`
}

type Controller struct {
	mu         sync.RWMutex
	resources  *resource.Manager
	pose       *mount.PoseTracker
	states     map[string]State
	generation int64
}

func NewController(resources *resource.Manager, pose *mount.PoseTracker) *Controller {
	return &Controller{resources: resources, pose: pose, states: map[string]State{}}
}

func (controller *Controller) State(id string) (State, bool) {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	state, ok := controller.states[id]
	return state, ok
}

func (controller *Controller) List() []State {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	result := make([]State, 0, len(controller.states))
	for _, state := range controller.states {
		result = append(result, state)
	}
	return result
}

func (controller *Controller) update(state State) State {
	state.LastUpdatedAt = time.Now().UTC()
	controller.states[state.ID] = state
	return state
}
