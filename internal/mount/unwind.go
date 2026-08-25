package mount

import (
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/resource"
)

type JointPlan struct {
	ID         string           `json:"id"`
	Direction  model.Direction  `json:"direction"`
	Mount      model.MotionPlan `json:"mount"`
	Dome       model.MotionPlan `json:"dome"`
	FinalTwist float64          `json:"final_twist"`
	Score      float64          `json:"score"`
}

func planFor(start float64, target float64, direction model.Direction, generation int64, revision string, twist float64) model.MotionPlan {
	travel := model.TravelForDirection(start, target, direction)
	return model.MotionPlan{
		ID:            uuid.NewString(),
		Generation:    generation,
		Direction:     direction,
		StartAzimuth:  model.NormalizeDegrees(start),
		TargetAzimuth: model.Advance(start, travel, direction),
		Travel:        travel,
		CableAngle:    twist,
		Revision:      revision,
		CreatedAt:     time.Now().UTC(),
	}
}

func JointUnwindPlan(mountStart float64, mountTarget float64, domeStart float64, domeTarget float64, currentTwist float64, generation int64, revision string, envelope resource.CableEnvelope) (JointPlan, error) {
	directions := []model.Direction{model.Clockwise, model.CounterClockwise}
	best := JointPlan{Score: math.Inf(1)}
	for _, direction := range directions {
		finalTwist, err := envelope.Route(mountStart, mountTarget, currentTwist, direction)
		if err != nil {
			continue
		}
		mountPlan := planFor(mountStart, mountTarget, direction, generation, revision, finalTwist)
		domePlan := planFor(domeStart, domeTarget, direction, generation, revision, finalTwist)
		score := mountPlan.Travel + domePlan.Travel + math.Abs(finalTwist)*0.05
		if score < best.Score {
			best = JointPlan{ID: uuid.NewString(), Direction: direction, Mount: mountPlan, Dome: domePlan, FinalTwist: finalTwist, Score: score}
		}
	}
	if best.ID == "" {
		return JointPlan{}, errors.New("no joint route satisfies cable envelope")
	}
	return best, nil
}

func RequiresUnwind(start float64, target float64, currentTwist float64) bool {
	short := model.ShortestDirection(start, target)
	travel := model.TravelForDirection(start, target, short)
	if short == model.CounterClockwise {
		travel = -travel
	}
	return math.Abs(currentTwist+travel) > 180
}
