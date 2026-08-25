package tracking

import (
	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/resource"
)

type CoordinatedPlan struct {
	SessionID string          `json:"session_id"`
	Joint     mount.JointPlan `json:"joint"`
	Follow    dome.FollowPlan `json:"follow"`
	Unwind    bool            `json:"unwind"`
}

func BuildCoordinatedPlan(session Session, mountState mount.State, domeState dome.State, currentTwist float64, envelope resource.CableEnvelope, planner *dome.FollowPlanner) (CoordinatedPlan, error) {
	follow, err := planner.Plan(session.ID, session.Pointing, domeState.Azimuth)
	if err != nil {
		return CoordinatedPlan{}, err
	}
	joint, err := mount.JointUnwindPlan(
		mountState.Azimuth,
		session.Pointing.Azimuth,
		domeState.Azimuth,
		follow.TargetAzimuth,
		currentTwist,
		session.MotionGeneration,
		session.Pointing.Revision,
		envelope,
	)
	if err != nil {
		planner.Remove(session.ID)
		return CoordinatedPlan{}, err
	}
	follow.Direction = joint.Direction
	return CoordinatedPlan{
		SessionID: session.ID,
		Joint:     joint,
		Follow:    follow,
		Unwind:    mount.RequiresUnwind(mountState.Azimuth, session.Pointing.Azimuth, currentTwist),
	}, nil
}

func (plan CoordinatedPlan) Covers(pointing model.Pointing, tolerance float64) bool {
	return model.AngularDistance(plan.Follow.TargetAzimuth, pointing.Azimuth) <= tolerance+model.AngularDistance(plan.Follow.TargetAzimuth, plan.Joint.Dome.TargetAzimuth)
}
