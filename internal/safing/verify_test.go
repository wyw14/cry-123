package safing_test

import (
	"testing"

	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/safing"
	"github.com/wyw14/cry-123/internal/tracking"
)

func TestTrackingCleanupCannotReopenDomeAfterRainSafing(t *testing.T) {
	mountController := mount.NewController()
	worker := guider.NewWorker(mountController, 0)
	trackingManager := tracking.NewManager(mountController, worker)
	domeController := dome.NewController()
	driver := dome.NewDriver(0)
	sequence := safing.NewSequence(mountController, domeController, driver, trackingManager)
	if _, err := domeController.Open("operator"); err != nil {
		t.Fatalf("open dome: %v", err)
	}
	snapshot := tracking.CaptureDome(domeController.State())
	planner := dome.NewFollowPlanner(dome.NewReferenceStore(0))
	followed, err := domeController.Follow(dome.FollowPlan{SessionID: "old-session", TargetAzimuth: 35, MotionToken: "motion-old"})
	if err != nil {
		t.Fatalf("start dome follow: %v", err)
	}
	snapshot.ExpectedOwner = followed.Owner
	snapshot.ExpectedRevision = followed.Revision
	report := sequence.Execute("rain", 0)
	if !report.Safe() {
		t.Fatalf("rain safing did not complete: %+v", report)
	}
	if tracking.CleanupSession(domeController, planner, "old-session", snapshot) {
		t.Fatal("stale tracking cleanup restored the dome after safing took ownership")
	}
	state := domeController.State()
	if state.Shutter != "closed" || !state.Latched || state.Owner == "operator" {
		t.Fatalf("rain-safe dome state was overwritten: %+v", state)
	}
	normal := dome.NewController()
	if _, err := normal.Open("operator"); err != nil {
		t.Fatalf("open normal dome: %v", err)
	}
	normalSnapshot := tracking.CaptureDome(normal.State())
	normalFollowed, err := normal.Follow(dome.FollowPlan{SessionID: "normal-session", TargetAzimuth: 42, MotionToken: "motion-normal"})
	if err != nil {
		t.Fatalf("start normal follow: %v", err)
	}
	normalSnapshot.ExpectedOwner = normalFollowed.Owner
	normalSnapshot.ExpectedRevision = normalFollowed.Revision
	if !tracking.CleanupSession(normal, planner, "normal-session", normalSnapshot) {
		t.Fatal("ordinary tracking cleanup could not restore the prior dome mode")
	}
}
