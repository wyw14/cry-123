package mount

import (
	"errors"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type Correction struct {
	SessionID  string    `json:"session_id"`
	Generation int64     `json:"generation"`
	Azimuth    float64   `json:"azimuth_delta"`
	Altitude   float64   `json:"altitude_delta"`
	AppliedAt  time.Time `json:"applied_at"`
}

func (controller *Controller) Correct(correction Correction) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if correction.Generation != controller.state.Generation {
		return errors.New("correction belongs to stale motion generation")
	}
	if controller.state.Mode == "parking" || controller.state.Mode == "parked" || controller.state.Mode == "stopped" {
		return errors.New("mount mode rejects guider correction")
	}
	if model.MaxAbs(correction.Azimuth, correction.Altitude) > 0.5 {
		return errors.New("correction exceeds guider limit")
	}
	controller.state.Azimuth = modelNormalize(controller.state.Azimuth + correction.Azimuth)
	controller.state.Altitude += correction.Altitude
	controller.state.LastCorrectionAt = correction.AppliedAt
	return nil
}

func modelNormalize(value float64) float64 {
	for value < 0 {
		value += 360
	}
	for value >= 360 {
		value -= 360
	}
	return value
}

func NewCorrection(sessionID string, generation int64, azimuth float64, altitude float64) Correction {
	return Correction{SessionID: sessionID, Generation: generation, Azimuth: azimuth, Altitude: altitude, AppliedAt: time.Now().UTC()}
}
