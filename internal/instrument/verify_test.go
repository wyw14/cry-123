package instrument

import (
	"testing"
	"time"

	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/resource"
)

func TestMeridianFlipInvalidatesPreparedInstrumentEnvelope(t *testing.T) {
	resources := resource.NewManager(time.Minute)
	pose := mount.NewPoseTracker()
	controller := NewController(resources, pose)
	blocker, err := resources.AcquireBundle("maintenance", "focal-rotator", "focal-sweep-zone")
	if err != nil {
		t.Fatalf("reserve focal zone: %v", err)
	}
	prepared, err := controller.Begin("A", "spectrograph")
	if err == nil || prepared.Stage != "prepared" {
		t.Fatalf("expected retryable prepared change, state=%+v err=%v", prepared, err)
	}
	resources.Release(blocker.ID)
	prepared, err = controller.Prepare(prepared.ID, 20)
	if err != nil || !prepared.Clearance.Valid {
		t.Fatalf("prepare clearance: state=%+v err=%v", prepared, err)
	}
	before := pose.Current()
	after := pose.MeridianFlip()
	if before.Revision == after.Revision || before.PierSide == after.PierSide {
		t.Fatalf("pier-side flip did not publish a new pose: before=%+v after=%+v", before, after)
	}
	if controller.ClearanceValid(prepared.ID) {
		t.Fatal("clearance remained valid after pier-side flip")
	}
	continued, err := controller.ContinuePrepared(prepared.ID)
	if err == nil || continued.Stage != "replan_required" {
		t.Fatalf("prepared change continued with stale envelope: state=%+v err=%v", continued, err)
	}
}
