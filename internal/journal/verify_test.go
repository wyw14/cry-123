package journal_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/journal"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/tracking"
)

func TestRecoveryLoadsMountReferenceBeforeTrackingControllers(t *testing.T) {
	mountController := mount.NewController()
	worker := guider.NewWorker(mountController, time.Second)
	manager := tracking.NewManager(mountController, worker)
	recovery := tracking.NewRecoveryController(manager)
	mountReferences := mount.NewReferenceManager()
	coordinates := ephemeris.NewReferenceStore()
	pointing := model.Pointing{Azimuth: 133, Altitude: 47, Revision: "coordinate-restored"}
	result, err := journal.RecoverAll(context.Background(), journal.RecoveryInput{
		MountReference: mount.Reference{Revision: "mount-reference-restored", AzimuthOffset: 3, AltitudeZero: 0.2},
		Coordinate:     "coordinate-restored",
		Pointings:      map[string]model.Pointing{"target": pointing},
		Target:         "target",
		TargetPointing: pointing,
	}, mountReferences, coordinates, recovery)
	if err != nil {
		t.Fatalf("recover system: %v", err)
	}
	defer manager.Cancel(result.Session.ID, "test complete")
	if !result.SafeOrder() {
		t.Fatalf("recovery started motion before references: %+v", result.Steps)
	}
	if !mountReferences.Ready() || !coordinates.Ready() {
		t.Fatal("recovery reported success without ready references")
	}
	if len(recovery.Started()) != 1 || result.Session.Pointing.Revision != coordinates.Revision() {
		t.Fatalf("recovered session is not bound to current coordinate revision: result=%+v revision=%s", result, coordinates.Revision())
	}
}
