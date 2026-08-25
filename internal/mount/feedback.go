package mount

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

func (controller *Controller) ApplyFeedback(feedback model.Feedback) (bool, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if feedback.ReceivedAt.IsZero() {
		feedback.ReceivedAt = time.Now().UTC()
	}
	// A feedback sample is only valid for the motion command it was generated
	// against. Once the operator retargets, Slew bumps the generation and a
	// late "at target" message from the superseded command must not be allowed
	// to mark the new target as arrived. Reject the stale sample instead of
	// letting it complete a motion it does not belong to.
	if feedback.Generation != controller.state.Generation {
		return false, fmt.Errorf("mount feedback generation %d does not match current motion generation %d", feedback.Generation, controller.state.Generation)
	}
	switch feedback.Axis {
	case model.Azimuth:
		controller.state.Azimuth = model.NormalizeDegrees(feedback.Position)
		controller.state.AzimuthArrived = feedback.AtTarget
	case model.Altitude:
		controller.state.Altitude = feedback.Position
		controller.state.AltitudeArrived = feedback.AtTarget
	default:
		return false, errors.New("unknown mount axis")
	}
	controller.feedback = append(controller.feedback, feedback)
	complete := controller.state.AzimuthArrived && controller.state.AltitudeArrived
	if complete {
		controller.state.Mode = "acquiring"
	}
	return complete, nil
}

func (controller *Controller) CurrentGeneration() int64 {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.state.Generation
}

func (controller *Controller) PendingAxes() []model.Axis {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	pending := []model.Axis{}
	if !controller.state.AzimuthArrived {
		pending = append(pending, model.Azimuth)
	}
	if !controller.state.AltitudeArrived {
		pending = append(pending, model.Altitude)
	}
	return pending
}
