package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/tracking"
	"github.com/wyw14/cry-123/internal/weather"
	"github.com/wyw14/cry-123/internal/web"
)

func (system *System) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC(), "mountReady": system.Mount.Ready(), "journal": system.Journal.Path()})
}

func (system *System) page(writer http.ResponseWriter, request *http.Request, name string) {
	page, ok := web.Page(name)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("page not found"))
		return
	}
	text(writer, http.StatusOK, "text/html; charset=utf-8", page)
}

func (system *System) nightStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, system.Registry.Status())
}

func (system *System) startNight(writer http.ResponseWriter, request *http.Request) {
	night := system.Nights.Start()
	operation := system.Operations.Begin("night-"+night.ID, 10)
	system.record("night.started", operation.Revision, map[string]any{"night": night, "operation": operation})
	writeJSON(writer, http.StatusCreated, map[string]any{"night": night, "operation": operation})
}

func (system *System) closeNight(writer http.ResponseWriter, request *http.Request) {
	night := system.Nights.Close()
	system.record("night.closed", uuid.NewString(), map[string]any{"night": night})
	writeJSON(writer, http.StatusOK, night)
}

func (system *System) mountStatus(writer http.ResponseWriter, request *http.Request) {
	pose := system.Pose.Current()
	writeJSON(writer, http.StatusOK, map[string]any{
		"state": system.Mount.State(), "generation": system.Mount.CurrentGeneration(),
		"plans": system.Mount.History(), "feedback": system.Mount.FeedbackHistory(),
		"reference": system.MountReference.Current(), "pose": pose,
		"pose_current": system.Pose.Matches(pose.Revision, pose.PierSide),
	})
}

type slewRequest struct {
	Target   string  `json:"target"`
	Azimuth  float64 `json:"azimuth"`
	Altitude float64 `json:"altitude"`
}

func (system *System) slewMount(writer http.ResponseWriter, request *http.Request) {
	var input slewRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	pointing := model.Pointing{Azimuth: model.NormalizeDegrees(input.Azimuth), Altitude: input.Altitude, Revision: uuid.NewString()}
	session, err := system.Tracking.Start(request.Context(), input.Target, pointing)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	plan, err := tracking.BuildCoordinatedPlan(session, system.Mount.State(), system.Dome.State(), 0, system.CableEnvelope, system.DomePlanner)
	if err != nil {
		_, _ = system.Tracking.Cancel(session.ID, err.Error())
		writeError(writer, http.StatusConflict, err)
		return
	}
	snapshot := tracking.CaptureDome(system.Dome.State())
	domeState, err := system.Dome.Follow(plan.Follow)
	if err != nil {
		_, _ = system.Tracking.Cancel(session.ID, err.Error())
		writeError(writer, http.StatusConflict, err)
		return
	}
	snapshot.ExpectedOwner = domeState.Owner
	snapshot.ExpectedRevision = domeState.Revision
	system.TrackingDome.Store(session.ID, snapshot)
	system.record("mount.slew", pointing.Revision, map[string]any{"session": session.ID, "plan": plan})
	writeJSON(writer, http.StatusAccepted, map[string]any{"session": session, "plan": plan, "dome": domeState})
}

func (system *System) parkMount(writer http.ResponseWriter, request *http.Request) {
	command := system.Mount.Park("operator-" + uuid.NewString())
	system.record("mount.park", command.Target.Revision, map[string]any{"command": command})
	writeJSON(writer, http.StatusAccepted, command)
}

func (system *System) flipMount(writer http.ResponseWriter, request *http.Request) {
	pose := system.Pose.MeridianFlip()
	system.record("mount.flip", pose.Revision, map[string]any{"pose": pose})
	writeJSON(writer, http.StatusOK, pose)
}

type feedbackRequest struct {
	Axis       model.Axis `json:"axis"`
	Generation int64      `json:"generation"`
	Position   float64    `json:"position"`
	AtTarget   bool       `json:"at_target"`
}

func (system *System) mountFeedback(writer http.ResponseWriter, request *http.Request) {
	var input feedbackRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	complete, err := system.Mount.ApplyFeedback(model.Feedback{Axis: input.Axis, Generation: input.Generation, Position: input.Position, AtTarget: input.AtTarget, ReceivedAt: time.Now().UTC()})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if input.Axis == model.Altitude {
		system.Pose.Update(input.Position)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"complete": complete, "state": system.Mount.State(), "pending": system.Mount.PendingAxes()})
}

func (system *System) trackingStatus(writer http.ResponseWriter, request *http.Request) {
	current, active := system.Tracking.Current()
	writeJSON(writer, http.StatusOK, map[string]any{
		"active": active, "current": current, "sessions": system.Tracking.List(),
		"guider_active": system.Guider.Active(current.ID), "corrections": system.Guider.CorrectionCount(current.ID),
		"recovered": system.TrackingRecovery.Started(),
	})
}

func (system *System) startTracking(writer http.ResponseWriter, request *http.Request) {
	var input slewRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	instant := ephemeris.FromUTC(time.Now().UTC())
	pointing, err := system.Resolver.Resolve(ephemeris.Target{Name: input.Target, RightAsc: input.Azimuth, Decline: input.Altitude}, instant, system.Site.LocalSiderealHour(time.Now().UTC()))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	session, err := system.Tracking.Start(request.Context(), input.Target, pointing)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, session)
}

func (system *System) cancelTracking(writer http.ResponseWriter, request *http.Request) {
	session, ok := system.Tracking.Current()
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("no active tracking session"))
		return
	}
	cancelled, err := system.Tracking.Cancel(session.ID, "operator cancelled")
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	restored := system.cleanupTrackingDome(session.ID)
	writeJSON(writer, http.StatusOK, map[string]any{"session": cancelled, "dome_restored": restored})
}

type timelineRequest struct {
	UTCLabel string `json:"utc_label"`
	TAINanos int64  `json:"tai_nanos"`
}

func (system *System) timelineStatus(writer http.ResponseWriter, request *http.Request) {
	var input timelineRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	frame, err := guider.NewFrame("timeline-probe", ephemeris.Instant{UTCLabel: input.UTCLabel, TAINanos: input.TAINanos, Scale: "TAI"}, 0, 0)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	point, err := tracking.AlignFrame(input.UTCLabel, frame, 5*time.Millisecond)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, point)
}

func (system *System) domeStatus(writer http.ResponseWriter, request *http.Request) {
	state := system.Dome.State()
	current, hasPlan := system.Tracking.Current()
	plan, hasFollow := system.DomePlanner.Current(current.ID)
	writeJSON(writer, http.StatusOK, map[string]any{
		"state": state, "aligned": system.Dome.Aligned(state.Azimuth, 0.1),
		"home": system.DomeReferences.Current(), "home_history": system.DomeReferences.History(),
		"history": system.Dome.History(), "tracking_active": hasPlan, "follow_active": hasFollow, "follow": plan,
	})
}

func (system *System) openDome(writer http.ResponseWriter, request *http.Request) {
	driver := system.DomeDriver.Open()
	result, err := system.Dome.Open("operator")
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	system.record("dome.open", result.Revision, map[string]any{"operation": result})
	writeJSON(writer, http.StatusAccepted, map[string]any{"operation": result, "driver": driver})
}

func (system *System) closeDome(writer http.ResponseWriter, request *http.Request) {
	evidence, err := system.Dome.CloseAndLatch(system.DomeDriver, "operator", time.Second)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	system.record("dome.close", evidence.Revision, map[string]any{"evidence": evidence, "operation": evidence.Operation()})
	writeJSON(writer, http.StatusOK, evidence)
}

type homeRequest struct {
	Offset float64 `json:"offset"`
}

func (system *System) rehomeDome(writer http.ResponseWriter, request *http.Request) {
	var input homeRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	reference := system.DomeReferences.Rehome(input.Offset)
	system.record("dome.rehome", reference.Revision, map[string]any{"reference": reference})
	writeJSON(writer, http.StatusOK, reference)
}

type domeFeedbackRequest struct {
	MotionToken string  `json:"motion_token"`
	Azimuth     float64 `json:"azimuth"`
	AtTarget    bool    `json:"at_target"`
}

func (system *System) domeFeedback(writer http.ResponseWriter, request *http.Request) {
	var input domeFeedbackRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	err := system.Dome.ApplyFeedback(dome.Feedback{
		MotionToken: input.MotionToken,
		Azimuth:     input.Azimuth,
		AtTarget:    input.AtTarget,
		ReceivedAt:  time.Now().UTC(),
	})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"state": system.Dome.State()})
}

func (system *System) weatherStatus(writer http.ResponseWriter, request *http.Request) {
	lastSafing := system.Safing.Last()
	writeJSON(writer, http.StatusOK, map[string]any{
		"evidence": system.WeatherEvaluator.Current(), "danger": system.WeatherEvaluator.DangerActive(time.Now().UTC()),
		"since": system.WeatherEvaluator.DangerSince(), "last_safing": lastSafing, "safed": lastSafing.Safe(),
	})
}

func (system *System) sampleWeather(writer http.ResponseWriter, request *http.Request) {
	var sample weather.Sample
	if err := decodeJSON(request, &sample); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	epoch := system.WeatherSampler.Add(sample)
	evidence := system.WeatherEvaluator.Evaluate()
	result := map[string]any{"epoch": epoch, "evidence": evidence}
	if !evidence.Safe {
		report := system.Safing.Execute("unsafe weather", time.Second)
		result["safing"] = report.Summary()
		result["safed"] = report.Safe()
	}
	system.record("weather.sample", evidence.Policy, result)
	writeJSON(writer, http.StatusOK, result)
}

func (system *System) journalStatus(writer http.ResponseWriter, request *http.Request) {
	events := system.Journal.Events()
	current := system.Operations.Current()
	writeJSON(writer, http.StatusOK, map[string]any{
		"count": len(events), "events": events, "operations": system.Operations.History(),
		"current": current, "current_valid": system.Operations.Valid(current.Owner, current.Revision),
	})
}

func (system *System) cleanupTrackingDome(sessionID string) bool {
	value, ok := system.TrackingDome.LoadAndDelete(sessionID)
	if !ok {
		return system.Dome.Release(sessionID)
	}
	snapshot, ok := value.(tracking.DomeSnapshot)
	if !ok {
		return false
	}
	return tracking.CleanupSession(system.Dome, system.DomePlanner, sessionID, snapshot)
}
