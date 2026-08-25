package safing

import (
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/tracking"
)

type Sequence struct {
	mount    *mount.Controller
	dome     *dome.Controller
	driver   *dome.Driver
	tracking *tracking.Manager
	last     Report
}

func NewSequence(mountController *mount.Controller, domeController *dome.Controller, driver *dome.Driver, trackingManager *tracking.Manager) *Sequence {
	return &Sequence{mount: mountController, dome: domeController, driver: driver, tracking: trackingManager}
}

func (sequence *Sequence) Execute(reason string, latchTimeout time.Duration) Report {
	started := time.Now().UTC()
	revision := uuid.NewString()
	barrier := NewBarrier("tracking", "mount", "dome-position", "dome-latch")
	if session, ok := sequence.tracking.Current(); ok {
		if _, err := sequence.tracking.Cancel(session.ID, reason); err != nil {
			barrier.Fail("tracking", err.Error())
		} else {
			barrier.Complete("tracking")
		}
	} else {
		barrier.Complete("tracking")
	}
	sequence.mount.Park("safing-" + revision)
	sequence.mount.CompletePark()
	barrier.Complete("mount")
	evidence, err := sequence.dome.CloseAndLatch(sequence.driver, "safing-"+revision, latchTimeout)
	if evidence.PositionConfirmed {
		barrier.Complete("dome-position")
	} else {
		barrier.Fail("dome-position", evidence.Message)
	}
	if err == nil && evidence.LatchConfirmed {
		barrier.Complete("dome-latch")
	} else {
		barrier.Fail("dome-latch", evidence.Message)
	}
	sequence.last = NewReport(started, barrier, revision)
	return sequence.last
}

func (sequence *Sequence) Last() Report {
	return sequence.last
}
