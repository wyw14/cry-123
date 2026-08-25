package dome_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/safing"
	"github.com/wyw14/cry-123/internal/tracking"
)

func TestDomeLatchTimeoutPreventsSafingCompletion(t *testing.T) {
	mountController := mount.NewController()
	trackingManager := tracking.NewManager(mountController, guider.NewWorker(mountController, time.Second))
	domeController := dome.NewController()
	driver := dome.NewDriver(0)
	driver.SetLatchConfirmation(false)
	sequence := safing.NewSequence(mountController, domeController, driver, trackingManager)
	report := sequence.Execute("rain", time.Millisecond)
	if report.Safe() {
		t.Fatalf("safing completed without latch confirmation: %+v", report)
	}
	if report.Failures["dome-latch"] == "" {
		t.Fatalf("latch timeout is absent from safing failures: %+v", report.Failures)
	}
	state := domeController.State()
	if state.Shutter != "closed" || state.Latched || state.Mode != "closing" {
		t.Fatalf("dome state hides unconfirmed latch: %+v", state)
	}
}
