package journal

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/tracking"
)

type RecoveryInput struct {
	MountReference mount.Reference           `json:"mount_reference"`
	Coordinate     string                    `json:"coordinate_revision"`
	Pointings      map[string]model.Pointing `json:"pointings"`
	Target         string                    `json:"target"`
	TargetPointing model.Pointing            `json:"target_pointing"`
}

type RecoveryResult struct {
	Steps     []string         `json:"steps"`
	Session   tracking.Session `json:"session"`
	StartedAt time.Time        `json:"started_at"`
	EndedAt   time.Time        `json:"ended_at"`
}

func RecoverAll(ctx context.Context, input RecoveryInput, mountReferences *mount.ReferenceManager, coordinates *ephemeris.ReferenceStore, trackingRecovery *tracking.RecoveryController) (RecoveryResult, error) {
	result := RecoveryResult{StartedAt: time.Now().UTC()}
	if err := mountReferences.Restore(input.MountReference); err != nil {
		return result, err
	}
	result.Steps = append(result.Steps, "mount_reference")
	if err := coordinates.Restore(input.Coordinate, input.Pointings); err != nil {
		return result, err
	}
	result.Steps = append(result.Steps, "coordinate_revision")
	if !mountReferences.Ready() || !coordinates.Ready() {
		return result, errors.New("recovery prerequisites are not ready")
	}
	session, err := trackingRecovery.Restore(ctx, input.Target, input.TargetPointing, mountReferences.Ready(), coordinates.Ready())
	if err != nil {
		return result, err
	}
	result.Session = session
	result.Steps = append(result.Steps, "tracking_controller")
	result.EndedAt = time.Now().UTC()
	return result, nil
}

func (result RecoveryResult) SafeOrder() bool {
	if len(result.Steps) < 3 {
		return false
	}
	return result.Steps[0] == "mount_reference" && result.Steps[1] == "coordinate_revision" && result.Steps[2] == "tracking_controller"
}
