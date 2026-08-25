package instrument

import (
	"errors"

	"github.com/wyw14/cry-123/internal/resource"
)

type Recovery struct {
	controller *Controller
}

func NewRecovery(controller *Controller) *Recovery {
	return &Recovery{controller: controller}
}

func (recovery *Recovery) Restore(state State) (State, error) {
	if state.ID == "" || state.Port == "" {
		return State{}, errors.New("instrument recovery state is incomplete")
	}
	if state.Stage == "rotating" || state.Stage == "connecting" || state.Stage == "calibrating" {
		lease, err := recovery.controller.resources.AcquireBundle(state.ID, "focal-rotator", "focal-sweep-zone")
		if err != nil {
			state.Stage = "recovery_blocked"
		} else {
			state.Lease = lease
		}
	}
	recovery.controller.mu.Lock()
	recovery.controller.update(state)
	recovery.controller.mu.Unlock()
	return state, nil
}

func (recovery *Recovery) Fence(state State) bool {
	owner := recovery.controller.resources.Owner("focal-rotator")
	return owner == "" || owner == state.ID
}

func (recovery *Recovery) Snapshot() resource.Snapshot {
	return recovery.controller.resources.Snapshot()
}
