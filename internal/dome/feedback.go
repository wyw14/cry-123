package dome

import (
	"errors"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type Feedback struct {
	MotionToken string    `json:"motion_token"`
	Azimuth     float64   `json:"azimuth"`
	AtTarget    bool      `json:"at_target"`
	ReceivedAt  time.Time `json:"received_at"`
}

func (controller *Controller) ApplyFeedback(feedback Feedback) error {
	state := controller.State()
	if feedback.MotionToken == "" || feedback.MotionToken != state.MotionToken {
		return errors.New("dome feedback token does not match current motion")
	}
	controller.update(func(value *State) {
		value.Azimuth = model.NormalizeDegrees(feedback.Azimuth)
		if feedback.AtTarget {
			value.Mode = "following"
		}
	})
	return nil
}

func (controller *Controller) Aligned(target float64, tolerance float64) bool {
	return model.AngularDistance(controller.State().Azimuth, target) <= tolerance
}
