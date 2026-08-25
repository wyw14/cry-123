package api

import (
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/instrument"
	"github.com/wyw14/cry-123/internal/journal"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/tracking"
	"github.com/wyw14/cry-123/internal/weather"
	"github.com/wyw14/cry-123/internal/web"
)

func (system *System) systemStatus(writer http.ResponseWriter, request *http.Request) {
	snapshot := system.Resources.Snapshot()
	writeJSON(writer, http.StatusOK, map[string]any{
		"site": system.Site.Snapshot(), "devices": system.Registry.Devices(),
		"night_generation": system.Nights.Generation(), "night_active": system.Registry.IsNightActive(),
		"pages": web.Names(), "resource_owners": snapshot.ActiveOwners(),
		"mount_reference_ready": system.MountReference.Ready(), "coordinate_ready": system.CoordinateRefs.Ready(),
		"coordinate_revision": system.CoordinateRefs.Revision(), "coordinate_values": system.CoordinateRefs.Values(),
	})
}

type siteRequest struct {
	Name string `json:"name"`
}

func (system *System) updateSite(writer http.ResponseWriter, request *http.Request) {
	var input siteRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	system.Site.Rename(input.Name)
	writeJSON(writer, http.StatusOK, system.Site.Snapshot())
}

type targetRequest struct {
	Name      string  `json:"name"`
	RightAsc  float64 `json:"right_ascension"`
	Decline   float64 `json:"declination"`
	FastMover bool    `json:"fast_mover"`
}

func (system *System) resolveTarget(writer http.ResponseWriter, request *http.Request) {
	var input targetRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	target := ephemeris.Target{Name: input.Name, RightAsc: input.RightAsc, Decline: input.Decline, FastMover: input.FastMover}
	pointing, err := system.Resolver.ResolveUTC(target, time.Now().UTC(), system.Site.LocalSiderealHour(time.Now().UTC()))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	last, found := system.Resolver.Last(target.Name)
	writeJSON(writer, http.StatusOK, map[string]any{"catalog_id": system.Resolver.CatalogID(target), "pointing": pointing, "last": last, "found": found})
}

type guiderFrameRequest struct {
	SessionID string    `json:"session_id"`
	Captured  time.Time `json:"captured"`
	ErrorX    float64   `json:"error_x"`
	ErrorY    float64   `json:"error_y"`
	Limit     float64   `json:"limit"`
}

func (system *System) processGuiderFrame(writer http.ResponseWriter, request *http.Request) {
	var input guiderFrameRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Captured.IsZero() {
		input.Captured = time.Now().UTC()
	}
	frame, err := guider.NewFrameAt(input.SessionID, input.Captured, input.ErrorX, input.ErrorY)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	calibration, ready := system.Calibration.Current()
	azimuth, altitude := calibration.Convert(frame.ErrorX, frame.ErrorY)
	point, err := tracking.AlignFrame(input.Captured.Format(time.RFC3339Nano), frame, 5*time.Millisecond)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"frame": frame, "age": frame.Age(ephemeris.FromUTC(time.Now().UTC())), "within": frame.Within(input.Limit),
		"calibration_ready": ready, "azimuth_correction": azimuth, "altitude_correction": altitude,
		"timeline": point, "continuous": tracking.TimelineContinuous([]tracking.TimelinePoint{point}, time.Second),
	})
}

type poseRequest struct {
	Altitude float64 `json:"altitude"`
}

func (system *System) updateMountPose(writer http.ResponseWriter, request *http.Request) {
	var input poseRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	pose := system.Pose.Update(input.Altitude)
	writeJSON(writer, http.StatusOK, map[string]any{"pose": pose, "current": system.Pose.Matches(pose.Revision, pose.PierSide)})
}

type mountReferenceRequest struct {
	Revision      string  `json:"revision"`
	AzimuthOffset float64 `json:"azimuth_offset"`
	AltitudeZero  float64 `json:"altitude_zero"`
	RawAzimuth    float64 `json:"raw_azimuth"`
	RawAltitude   float64 `json:"raw_altitude"`
}

func (system *System) restoreMountReference(writer http.ResponseWriter, request *http.Request) {
	var input mountReferenceRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Revision == "" {
		input.Revision = uuid.NewString()
	}
	reference := mount.Reference{Revision: input.Revision, AzimuthOffset: input.AzimuthOffset, AltitudeZero: input.AltitudeZero}
	if err := system.MountReference.Restore(reference); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	azimuth, altitude, err := system.MountReference.Apply(input.RawAzimuth, input.RawAltitude)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"reference": system.MountReference.Current(), "azimuth": azimuth, "altitude": altitude})
}

type stopRequest struct {
	Reason string `json:"reason"`
}

func (system *System) stopMount(writer http.ResponseWriter, request *http.Request) {
	var input stopRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, system.Mount.Stop(input.Reason))
}

type trackingRequest struct {
	ID string `json:"id"`
}

func (system *System) completeTracking(writer http.ResponseWriter, request *http.Request) {
	var input trackingRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.ID == "" {
		current, ok := system.Tracking.Current()
		if !ok {
			writeError(writer, http.StatusNotFound, errors.New("no active tracking session"))
			return
		}
		input.ID = current.ID
	}
	if _, ok := system.Tracking.Get(input.ID); !ok {
		writeError(writer, http.StatusNotFound, errors.New("tracking session not found"))
		return
	}
	completed, err := system.Tracking.Complete(input.ID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"session": completed, "dome_restored": system.cleanupTrackingDome(input.ID)})
}

type latchRequest struct {
	Enabled bool `json:"enabled"`
}

func (system *System) setDomeLatchConfirmation(writer http.ResponseWriter, request *http.Request) {
	var input latchRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	system.DomeDriver.SetLatchConfirmation(input.Enabled)
	writeJSON(writer, http.StatusOK, map[string]any{"enabled": input.Enabled})
}

type releaseRequest struct {
	Owner string `json:"owner"`
}

func (system *System) releaseDome(writer http.ResponseWriter, request *http.Request) {
	var input releaseRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"released": system.Dome.Release(input.Owner), "state": system.Dome.State()})
}

func (system *System) domeHomeReference(writer http.ResponseWriter, request *http.Request) {
	reference, err := system.DomeReferences.Resolve(chi.URLParam(request, "revision"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, reference)
}

type weatherPolicyRequest struct {
	MaxWindMPS  float64       `json:"max_wind_mps"`
	MaxHumidity float64       `json:"max_humidity"`
	ValidFor    time.Duration `json:"valid_for"`
}

func (system *System) updateWeatherPolicy(writer http.ResponseWriter, request *http.Request) {
	var input weatherPolicyRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	policy := weather.DefaultPolicy().Replace(input.MaxWindMPS, input.MaxHumidity, input.ValidFor)
	system.WeatherEvaluator.UpdatePolicy(policy)
	writeJSON(writer, http.StatusOK, map[string]any{"policy": policy, "evidence": system.WeatherEvaluator.Evaluate()})
}

func (system *System) snapshotStatus(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := journal.ReadSnapshot(filepath.Join(system.dataDir, "snapshot.json"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	mountState, found := snapshot.Value("mount")
	writeJSON(writer, http.StatusOK, map[string]any{"snapshot": snapshot, "mount": mountState, "mount_found": found})
}

func (system *System) recoverSystem(writer http.ResponseWriter, request *http.Request) {
	var input journal.RecoveryInput
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	result, err := journal.RecoverAll(request.Context(), input, system.MountReference, system.CoordinateRefs, system.TrackingRecovery)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"result": result, "safe_order": result.SafeOrder()})
}

type instrumentPrepareRequest struct {
	ID            string  `json:"id"`
	Counterweight float64 `json:"counterweight"`
}

func (system *System) prepareInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var input instrumentPrepareRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := system.Instruments.Prepare(input.ID, input.Counterweight)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	stored, found := system.Instruments.State(input.ID)
	writeJSON(writer, http.StatusOK, map[string]any{
		"state": state, "stored": stored, "found": found, "clearance_valid": system.Instruments.ClearanceValid(input.ID),
	})
}

func (system *System) continueInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var input advanceRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := system.Instruments.ContinuePrepared(input.ID)
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"state": state, "error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

type abortRequest struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

func (system *System) abortInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var input abortRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := system.Instruments.Abort(input.ID, input.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (system *System) restoreInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var state instrument.State
	if err := decodeJSON(request, &state); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	restored, err := system.InstrumentRecovery.Restore(state)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"state": restored, "fenced": system.InstrumentRecovery.Fence(restored),
		"resources": system.InstrumentRecovery.Snapshot(), "lease_resources": instrument.LeaseResources(restored.Lease),
	})
}
