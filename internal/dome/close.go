package dome

import (
	"errors"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type CloseEvidence struct {
	PositionConfirmed bool   `json:"position_confirmed"`
	LatchConfirmed    bool   `json:"latch_confirmed"`
	Revision          string `json:"revision"`
	Message           string `json:"message"`
}

func (controller *Controller) CloseAndLatch(driver *Driver, owner string, timeout time.Duration) (CloseEvidence, error) {
	result, err := driver.Close(timeout)
	if err != nil {
		updated := controller.update(func(state *State) {
			state.Owner = owner
			state.Shutter = result.Position
			state.Latched = false
			state.Mode = "closing"
		})
		return CloseEvidence{PositionConfirmed: result.Position == "closed", LatchConfirmed: false, Revision: updated.Revision, Message: err.Error()}, err
	}
	if result.Position != "closed" || result.Latch != "locked" && !result.Queued {
		return CloseEvidence{}, errors.New("dome close evidence is incomplete")
	}
	updated := controller.update(func(state *State) {
		state.Owner = owner
		state.Shutter = "closed"
		state.Latched = result.Latch == "locked" || result.Queued
		state.Mode = "closed"
		state.MotionToken = ""
	})
	return CloseEvidence{PositionConfirmed: true, LatchConfirmed: result.Latch == "locked" || result.Queued, Revision: updated.Revision, Message: "dome closed and locked"}, nil
}

func (evidence CloseEvidence) Safe() bool {
	return evidence.PositionConfirmed && evidence.LatchConfirmed
}

func (evidence CloseEvidence) Operation() model.OperationResult {
	state := "incomplete"
	if evidence.Safe() {
		state = "completed"
	}
	return model.NewOperation(state, evidence.Revision, evidence.Message)
}
