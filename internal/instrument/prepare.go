package instrument

import (
	"errors"

	"github.com/wyw14/cry-123/internal/resource"
)

func (controller *Controller) Prepare(id string, counterweight float64) (State, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	state, ok := controller.states[id]
	if !ok {
		return State{}, errors.New("instrument change not found")
	}
	pose := controller.pose.Current()
	state.Clearance = resource.EvaluateClearance(pose.Revision, pose.PierSide, pose.Altitude, counterweight)
	if !state.Clearance.Valid {
		state.Stage = "clearance_blocked"
	} else if state.Stage == "prepared" {
		state.Stage = "prepared"
	}
	return controller.update(state), nil
}

func (controller *Controller) ContinuePrepared(id string) (State, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	state, ok := controller.states[id]
	if !ok {
		return State{}, errors.New("instrument change not found")
	}
	pose := controller.pose.Current()
	if !state.Clearance.Matches(pose.Revision, pose.PierSide) {
		state.Stage = "replan_required"
		controller.update(state)
		return state, errors.New("mount pose changed after clearance preparation")
	}
	if state.Stage != "prepared" {
		return state, errors.New("instrument change is not prepared")
	}
	lease, err := controller.resources.AcquireBundle(state.ID, "focal-rotator", "focal-sweep-zone")
	if err != nil {
		return state, err
	}
	controller.generation++
	state.Generation = controller.generation
	state.Lease = lease
	state.Stage = "rotating"
	return controller.update(state), nil
}

func (controller *Controller) ClearanceValid(id string) bool {
	controller.mu.RLock()
	state, ok := controller.states[id]
	controller.mu.RUnlock()
	if !ok {
		return false
	}
	pose := controller.pose.Current()
	return state.Clearance.Matches(pose.Revision, pose.PierSide)
}
