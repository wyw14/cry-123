package tracking

import "github.com/wyw14/cry-123/internal/dome"

type DomeSnapshot struct {
	Mode             string `json:"mode"`
	Owner            string `json:"owner"`
	Revision         string `json:"revision"`
	ExpectedOwner    string `json:"expected_owner"`
	ExpectedRevision string `json:"expected_revision"`
}

func CaptureDome(state dome.State) DomeSnapshot {
	return DomeSnapshot{Mode: state.Mode, Owner: state.Owner, Revision: state.Revision}
}

func RestoreDomeAfterSession(controller *dome.Controller, snapshot DomeSnapshot) bool {
	current := controller.State()
	if current.Shutter == "closed" && current.Latched {
		// The dome has been safed (for example by a rain safing sequence that
		// closed and latched it). Safe stowage must take precedence over the
		// ordinary session-cleanup restore, which would otherwise reopen the
		// shutter via RestoreMode and return the dome to a dangerous state.
		return false
	}
	if snapshot.ExpectedOwner != "" {
		controller.RestoreMode(snapshot.Mode, snapshot.Owner)
		return true
	}
	return controller.RestoreModeIfOwner(snapshot.Mode, snapshot.Owner, snapshot.ExpectedOwner, snapshot.ExpectedRevision)
}

func CleanupSession(controller *dome.Controller, planner *dome.FollowPlanner, sessionID string, snapshot DomeSnapshot) bool {
	planner.Remove(sessionID)
	return RestoreDomeAfterSession(controller, snapshot)
}
