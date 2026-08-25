package dome

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/model"
)

type FollowPlan struct {
	ID            string          `json:"id"`
	SessionID     string          `json:"session_id"`
	HomeRevision  string          `json:"home_revision"`
	MountRevision string          `json:"mount_revision"`
	TargetAzimuth float64         `json:"target_azimuth"`
	Direction     model.Direction `json:"direction"`
	MotionToken   string          `json:"motion_token"`
	CreatedAt     time.Time       `json:"created_at"`
}

type FollowPlanner struct {
	mu         sync.RWMutex
	references *ReferenceStore
	plans      map[string]FollowPlan
}

func NewFollowPlanner(references *ReferenceStore) *FollowPlanner {
	return &FollowPlanner{references: references, plans: map[string]FollowPlan{}}
}

func (planner *FollowPlanner) Plan(sessionID string, pointing model.Pointing, currentAzimuth float64) (FollowPlan, error) {
	if sessionID == "" || pointing.Revision == "" {
		return FollowPlan{}, errors.New("session and mount revision are required")
	}
	// Read the live home reference so that plans started after a rehome pick up
	// the new offset and revision. In-flight plans keep their captured baseline
	// because each FollowPlan stores its own HomeRevision and TargetAzimuth.
	reference := planner.references.Current()
	target := model.NormalizeDegrees(pointing.Azimuth + reference.Offset)
	plan := FollowPlan{
		ID:            uuid.NewString(),
		SessionID:     sessionID,
		HomeRevision:  reference.Revision,
		MountRevision: pointing.Revision,
		TargetAzimuth: target,
		Direction:     model.ShortestDirection(currentAzimuth, target),
		MotionToken:   uuid.NewString(),
		CreatedAt:     time.Now().UTC(),
	}
	planner.mu.Lock()
	planner.plans[sessionID] = plan
	planner.mu.Unlock()
	return plan, nil
}

func (planner *FollowPlanner) Current(sessionID string) (FollowPlan, bool) {
	planner.mu.RLock()
	defer planner.mu.RUnlock()
	plan, ok := planner.plans[sessionID]
	return plan, ok
}

func (planner *FollowPlanner) Remove(sessionID string) {
	planner.mu.Lock()
	delete(planner.plans, sessionID)
	planner.mu.Unlock()
}
