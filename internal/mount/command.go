package mount

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/model"
)

type Command struct {
	ID         string         `json:"id"`
	Generation int64          `json:"generation"`
	Kind       string         `json:"kind"`
	Target     model.Pointing `json:"target"`
	SessionID  string         `json:"session_id"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (controller *Controller) Slew(target model.Pointing, sessionID string, direction model.Direction) (Command, error) {
	if target.Altitude < 0 || target.Altitude > 90 {
		return Command{}, errors.New("target altitude is outside mount range")
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.state.Generation++
	plan := planFor(controller.state.Azimuth, target.Azimuth, direction, controller.state.Generation, target.Revision, 0)
	controller.state.Mode = "slewing"
	controller.state.Coordinate = target.Revision
	controller.state.CurrentPlan = plan
	controller.state.AzimuthArrived = false
	controller.state.AltitudeArrived = false
	controller.history = append(controller.history, plan)
	return Command{ID: uuid.NewString(), Generation: controller.state.Generation, Kind: "slew", Target: target, SessionID: sessionID, CreatedAt: time.Now().UTC()}, nil
}

func (controller *Controller) Park(sessionID string) Command {
	target := model.Pointing{Azimuth: 180, Altitude: 20, Revision: controller.clock.Next()}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	direction := model.ShortestDirection(controller.state.Azimuth, target.Azimuth)
	plan := planFor(controller.state.Azimuth, target.Azimuth, direction, controller.state.Generation, target.Revision, 0)
	controller.state.Mode = "slewing"
	controller.state.Coordinate = target.Revision
	controller.state.CurrentPlan = plan
	controller.state.AzimuthArrived = false
	controller.state.AltitudeArrived = false
	controller.history = append(controller.history, plan)
	return Command{ID: uuid.NewString(), Generation: controller.state.Generation, Kind: "park", Target: target, SessionID: sessionID, CreatedAt: time.Now().UTC()}
}

func (controller *Controller) Stop(reason string) model.OperationResult {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.state.Mode = "stopped"
	return model.NewOperation("stopped", controller.clock.Next(), reason)
}

func (controller *Controller) CompletePark() {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.state.Mode = "parked"
	controller.state.Azimuth = 180
	controller.state.Altitude = 20
}
