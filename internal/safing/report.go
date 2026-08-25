package safing

import (
	"time"

	"github.com/google/uuid"
)

type Report struct {
	ID        string            `json:"id"`
	State     string            `json:"state"`
	Revision  string            `json:"revision"`
	Failures  map[string]string `json:"failures"`
	StartedAt time.Time         `json:"started_at"`
	EndedAt   time.Time         `json:"ended_at"`
}

func NewReport(started time.Time, barrier *Barrier, revision string) Report {
	state := "incomplete"
	if barrier.Done() {
		state = "safed"
	}
	return Report{ID: uuid.NewString(), State: state, Revision: revision, Failures: barrier.Failures(), StartedAt: started, EndedAt: time.Now().UTC()}
}

func (report Report) Safe() bool {
	return report.State == "safed" && len(report.Failures) == 0
}

func (report Report) Duration() time.Duration {
	return report.EndedAt.Sub(report.StartedAt)
}

func (report Report) Summary() map[string]any {
	return map[string]any{"id": report.ID, "state": report.State, "failures": report.Failures, "duration_ms": report.Duration().Milliseconds()}
}
