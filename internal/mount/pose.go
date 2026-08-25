package mount

import (
	"sync"

	"github.com/wyw14/cry-123/internal/model"
)

type Pose struct {
	PierSide string  `json:"pier_side"`
	Altitude float64 `json:"altitude"`
	Revision string  `json:"revision"`
}

type PoseTracker struct {
	mu    sync.RWMutex
	clock *model.RevisionClock
	pose  Pose
}

func NewPoseTracker() *PoseTracker {
	clock := model.NewRevisionClock("pose")
	return &PoseTracker{clock: clock, pose: Pose{PierSide: "east", Altitude: 45, Revision: clock.Next()}}
}

func (tracker *PoseTracker) Current() Pose {
	tracker.mu.RLock()
	defer tracker.mu.RUnlock()
	return tracker.pose
}

func (tracker *PoseTracker) Update(altitude float64) Pose {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()
	tracker.pose.Altitude = altitude
	tracker.pose.Revision = tracker.clock.Next()
	return tracker.pose
}

func (tracker *PoseTracker) MeridianFlip() Pose {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()
	if tracker.pose.PierSide == "east" {
		tracker.pose.PierSide = "west"
	} else {
		tracker.pose.PierSide = "east"
	}
	tracker.pose.Revision = tracker.clock.Next()
	return tracker.pose
}

func (tracker *PoseTracker) Matches(revision string, pierSide string) bool {
	pose := tracker.Current()
	return pose.Revision == revision && pose.PierSide == pierSide
}
