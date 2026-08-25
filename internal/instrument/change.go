package instrument

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/resource"
)

func (controller *Controller) Begin(port string, instrument string) (State, error) {
	if port == "" || instrument == "" {
		return State{}, errors.New("port and instrument are required")
	}
	id := uuid.NewString()
	lease, err := controller.resources.AcquireBundle(id, "focal-rotator", "focal-sweep-zone")
	if err != nil {
		state := State{ID: id, Port: port, Instrument: instrument, Stage: "prepared", LastUpdatedAt: time.Now().UTC()}
		controller.mu.Lock()
		controller.update(state)
		controller.mu.Unlock()
		return state, err
	}
	controller.mu.Lock()
	controller.generation++
	state := State{ID: id, Port: port, Instrument: instrument, Stage: "rotating", Generation: controller.generation, Lease: lease}
	controller.update(state)
	controller.mu.Unlock()
	return state, nil
}

func (controller *Controller) Advance(id string) (State, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	state, ok := controller.states[id]
	if !ok {
		return State{}, errors.New("instrument change not found")
	}
	switch state.Stage {
	case "rotating":
		state.Stage = "connecting"
	case "connecting":
		state.Stage = "calibrating"
	case "calibrating":
		state.Stage = "ready"
		controller.resources.Release(state.Lease.ID)
	case "prepared":
		return state, errors.New("prepared change must acquire mechanical resources")
	default:
		return state, errors.New("instrument change cannot advance")
	}
	return controller.update(state), nil
}

func (controller *Controller) Abort(id string, reason string) (State, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	state, ok := controller.states[id]
	if !ok {
		return State{}, errors.New("instrument change not found")
	}
	controller.resources.Release(state.Lease.ID)
	state.Stage = "aborted: " + reason
	return controller.update(state), nil
}

func (controller *Controller) Owner() string {
	return controller.resources.Owner("focal-rotator")
}

func LeaseResources(lease resource.Lease) []string {
	return append([]string(nil), lease.Resources...)
}
