package dome

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/model"
)

func (controller *Controller) Open(owner string) (model.OperationResult, error) {
	state := controller.State()
	if state.Owner != "" && state.Owner != owner {
		return model.OperationResult{}, errors.New("dome is controlled by another owner")
	}
	updated := controller.update(func(value *State) {
		value.Owner = owner
		value.Shutter = "open"
		value.Latched = false
		value.Mode = "following"
		value.MotionToken = uuid.NewString()
	})
	return model.NewOperation("open", updated.Revision, "shutter opened"), nil
}

func (controller *Controller) Follow(plan FollowPlan) (State, error) {
	state := controller.State()
	if state.Shutter != "open" {
		return State{}, errors.New("shutter must be open before following")
	}
	return controller.update(func(value *State) {
		value.Azimuth = plan.TargetAzimuth
		value.Mode = "following"
		value.Owner = plan.SessionID
		value.MotionToken = plan.MotionToken
	}), nil
}

func (controller *Controller) Release(owner string) bool {
	state := controller.State()
	if state.Owner != owner {
		return false
	}
	controller.update(func(value *State) {
		value.Owner = ""
		value.Mode = "manual"
		value.MotionToken = ""
	})
	return true
}

func (controller *Controller) RestoreModeIfOwner(mode string, owner string, expectedOwner string, expectedRevision string) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.state.Owner != expectedOwner || controller.state.Revision != expectedRevision {
		return false
	}
	controller.state.Mode = mode
	controller.state.Owner = owner
	controller.state.MotionToken = ""
	controller.state.Revision = controller.clock.Next()
	controller.state.UpdatedAt = time.Now().UTC()
	controller.history = append(controller.history, controller.state)
	return true
}

func (controller *Controller) RestoreMode(mode string, owner string) State {
	return controller.update(func(state *State) {
		state.Mode = mode
		state.Owner = owner
		if mode == "following" {
			state.Shutter = "open"
			state.Latched = false
		}
	})
}
