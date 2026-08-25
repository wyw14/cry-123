package resource

import (
	"errors"
	"math"

	"github.com/wyw14/cry-123/internal/model"
)

type CableEnvelope struct {
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
}

func DefaultCableEnvelope() CableEnvelope {
	return CableEnvelope{Minimum: -220, Maximum: 220}
}

func (envelope CableEnvelope) Contains(angle float64) bool {
	return angle >= envelope.Minimum && angle <= envelope.Maximum
}

func (envelope CableEnvelope) Route(start float64, target float64, currentTwist float64, direction model.Direction) (float64, error) {
	travel := model.TravelForDirection(start, target, direction)
	midpoint := model.InterpolateAngle(start, target, 0.5, direction)
	midTravel := model.TravelForDirection(start, midpoint, direction)
	if direction == model.CounterClockwise {
		travel = -travel
		midTravel = -midTravel
	}
	finalTwist := currentTwist + travel
	if !envelope.Contains(currentTwist+midTravel) || !envelope.Contains(finalTwist) {
		return finalTwist, errors.New("cable envelope exceeded")
	}
	return finalTwist, nil
}

type Clearance struct {
	PoseRevision string  `json:"pose_revision"`
	PierSide     string  `json:"pier_side"`
	Millimeters  float64 `json:"millimeters"`
	Valid        bool    `json:"valid"`
}

func EvaluateClearance(poseRevision string, pierSide string, altitude float64, counterweight float64) Clearance {
	base := 240 - math.Abs(altitude-45)*2.2 - math.Abs(counterweight)*0.4
	return Clearance{PoseRevision: poseRevision, PierSide: pierSide, Millimeters: base, Valid: base >= 50}
}

func (clearance Clearance) Matches(poseRevision string, pierSide string) bool {
	return clearance.Valid && clearance.PoseRevision == poseRevision && clearance.PierSide == pierSide
}
