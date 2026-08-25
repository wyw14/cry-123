package tracking_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/tracking"
)

func TestAcquisitionCancellationStopsGuiderCorrections(t *testing.T) {
	controller := mount.NewController()
	worker := guider.NewWorker(controller, time.Millisecond)
	manager := tracking.NewManager(controller, worker)
	session, err := manager.Start(context.Background(), "clouded-target", model.Pointing{Azimuth: 75, Altitude: 55, Revision: "target-1"})
	if err != nil {
		t.Fatalf("start tracking: %v", err)
	}
	defer worker.Stop(session.ID)
	deadline := time.Now().Add(200 * time.Millisecond)
	for worker.CorrectionCount(session.ID) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if _, err := manager.Cancel(session.ID, "cloud cover"); err != nil {
		t.Fatalf("cancel tracking: %v", err)
	}
	if worker.Active(session.ID) {
		t.Fatal("cancelled session still owns an active guider loop")
	}
	before := worker.CorrectionCount(session.ID)
	controller.Park("operator-park")
	time.Sleep(8 * time.Millisecond)
	after := worker.CorrectionCount(session.ID)
	if after != before {
		t.Fatalf("guider corrections continued after cancellation: before=%d after=%d", before, after)
	}
}
