package mount

import (
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type State struct {
	Azimuth          float64          `json:"azimuth"`
	Altitude         float64          `json:"altitude"`
	Mode             string           `json:"mode"`
	Generation       int64            `json:"generation"`
	Coordinate       string           `json:"coordinate_revision"`
	Reference        string           `json:"reference_revision"`
	CurrentPlan      model.MotionPlan `json:"current_plan"`
	AzimuthArrived   bool             `json:"azimuth_arrived"`
	AltitudeArrived  bool             `json:"altitude_arrived"`
	LastCorrectionAt time.Time        `json:"last_correction_at,omitempty"`
}

type Controller struct {
	mu       sync.RWMutex
	clock    *model.RevisionClock
	state    State
	history  []model.MotionPlan
	feedback []model.Feedback
}

func NewController() *Controller {
	return &Controller{
		clock: model.NewRevisionClock("mount"),
		state: State{Mode: "parked", Reference: "mount-reference-initial"},
	}
}

func (controller *Controller) State() State {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.state
}

func (controller *Controller) History() []model.MotionPlan {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return append([]model.MotionPlan(nil), controller.history...)
}

func (controller *Controller) FeedbackHistory() []model.Feedback {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return append([]model.Feedback(nil), controller.feedback...)
}

func (controller *Controller) Ready() bool {
	state := controller.State()
	return state.Reference != "" && state.Mode != "fault"
}
