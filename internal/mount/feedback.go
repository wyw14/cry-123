package mount

import (
	"errors"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

func (controller *Controller) ApplyFeedback(feedback model.Feedback) (bool, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if feedback.Generation != controller.state.Generation {
		controller.feedback = append(controller.feedback, feedback)
		return false, errors.New("stale motion generation")
	}
	if feedback.ReceivedAt.IsZero() {
		feedback.ReceivedAt = time.Now().UTC()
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
