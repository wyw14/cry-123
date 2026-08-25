package mount

import (
	"testing"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

func TestLateSlewAckCannotCompleteNextTargetMotion(t *testing.T) {
	controller := NewController()
	first, err := controller.Slew(model.Pointing{Azimuth: 120, Altitude: 50, Revision: "target-b"}, "session-b", model.Clockwise)
	if err != nil {
		t.Fatalf("first slew: %v", err)
	}
	second, err := controller.Slew(model.Pointing{Azimuth: 210, Altitude: 45, Revision: "target-c"}, "session-c", model.Clockwise)
	if err != nil {
		t.Fatalf("second slew: %v", err)
	}
	if first.Generation == second.Generation {
		t.Fatal("successive slews share one motion generation")
	}
	complete, err := controller.ApplyFeedback(model.Feedback{Axis: model.Azimuth, Generation: first.Generation, Position: 120, AtTarget: true, ReceivedAt: time.Now().UTC()})
	if err == nil || complete {
		t.Fatalf("late feedback was accepted: complete=%v err=%v", complete, err)
	}
	complete, err = controller.ApplyFeedback(model.Feedback{Axis: model.Altitude, Generation: second.Generation, Position: 45, AtTarget: true, ReceivedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("current altitude feedback: %v", err)
	}
	if complete || controller.State().Mode == "acquiring" {
		t.Fatalf("new target completed before current azimuth arrived: %+v", controller.State())
	}
}
