package dome

import (
	"testing"

	"github.com/wyw14/cry-123/internal/model"
)

func TestNewDomeFollowUsesCurrentHomeReference(t *testing.T) {
	references := NewReferenceStore(0)
	planner := NewFollowPlanner(references)
	first, err := planner.Plan("session-before-home", model.Pointing{Azimuth: 100, Revision: "mount-1"}, 90)
	if err != nil {
		t.Fatalf("first plan: %v", err)
	}
	updated := references.Rehome(7)
	second, err := planner.Plan("session-after-home", model.Pointing{Azimuth: 100, Revision: "mount-2"}, 90)
	if err != nil {
		t.Fatalf("second plan: %v", err)
	}
	if second.HomeRevision != updated.Revision {
		t.Fatalf("new plan kept stale home revision %s, want %s", second.HomeRevision, updated.Revision)
	}
	if second.TargetAzimuth != 107 {
		t.Fatalf("new home offset was not applied, target=%v", second.TargetAzimuth)
	}
	if first.HomeRevision == second.HomeRevision {
		t.Fatal("new and frozen plans unexpectedly share one home revision")
	}
	resolved, err := references.Resolve(first.HomeRevision)
	if err != nil || resolved.Offset != 0 {
		t.Fatalf("old plan reference is no longer traceable: reference=%+v err=%v", resolved, err)
	}
}
