package api

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/dome"
	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/guider"
	"github.com/wyw14/cry-123/internal/instrument"
	"github.com/wyw14/cry-123/internal/journal"
	"github.com/wyw14/cry-123/internal/model"
	"github.com/wyw14/cry-123/internal/mount"
	"github.com/wyw14/cry-123/internal/resource"
	"github.com/wyw14/cry-123/internal/safing"
	"github.com/wyw14/cry-123/internal/site"
	"github.com/wyw14/cry-123/internal/tracking"
	"github.com/wyw14/cry-123/internal/weather"
)

type System struct {
	Router             chi.Router
	Site               *site.Site
	Nights             *site.NightManager
	Registry           *site.Registry
	Resolver           *ephemeris.Resolver
	CoordinateRefs     *ephemeris.ReferenceStore
	Mount              *mount.Controller
	MountReference     *mount.ReferenceManager
	Pose               *mount.PoseTracker
	Resources          *resource.Manager
	Guider             *guider.Worker
	Calibration        *guider.CalibrationStore
	Tracking           *tracking.Manager
	TrackingRecovery   *tracking.RecoveryController
	Dome               *dome.Controller
	DomeReferences     *dome.ReferenceStore
	DomePlanner        *dome.FollowPlanner
	DomeDriver         *dome.Driver
	WeatherSampler     *weather.Sampler
	WeatherEvaluator   *weather.Evaluator
	Safing             *safing.Sequence
	Instruments        *instrument.Controller
	InstrumentRecovery *instrument.Recovery
	Journal            *journal.Store
	Operations         *journal.OperationLog
	CableEnvelope      resource.CableEnvelope
	TrackingDome       sync.Map
	dataDir            string
}

func NewSystem(dataDir string) (*System, error) {
	observatory := site.New("AstroDome North Ridge", 38.37, 97.61, 3180)
	nights := site.NewNightManager()
	registry := site.NewRegistry(observatory, nights)
	registry.Register(site.Device{ID: "mount-main", Kind: "alt-az mount"})
	registry.Register(site.Device{ID: "dome-main", Kind: "rotating dome"})
	registry.Register(site.Device{ID: "focal-bay", Kind: "instrument changer"})
	resolver := ephemeris.NewResolver()
	coordinateRefs := ephemeris.NewReferenceStore()
	mountController := mount.NewController()
	mountReference := mount.NewReferenceManager()
	_ = mountReference.Restore(mount.Reference{Revision: uuid.NewString(), AzimuthOffset: 0, AltitudeZero: 0})
	pose := mount.NewPoseTracker()
	resources := resource.NewManager(5 * time.Minute)
	guiderWorker := guider.NewWorker(mountController, 250*time.Millisecond)
	calibration := guider.NewCalibrationStore()
	_, _ = calibration.Update(0.012, 0)
	trackingManager := tracking.NewManager(mountController, guiderWorker)
	trackingRecovery := tracking.NewRecoveryController(trackingManager)
	domeController := dome.NewController()
	domeReferences := dome.NewReferenceStore(0)
	domePlanner := dome.NewFollowPlanner(domeReferences)
	domeDriver := dome.NewDriver(5 * time.Millisecond)
	weatherSampler := weather.NewSampler()
	weatherSampler.Add(weather.Sample{WindMPS: 2.5, Humidity: 25, Observed: time.Now().UTC()})
	weatherEvaluator := weather.NewEvaluator(weatherSampler, weather.DefaultPolicy())
	weatherEvaluator.Evaluate()
	safingSequence := safing.NewSequence(mountController, domeController, domeDriver, trackingManager)
	instruments := instrument.NewController(resources, pose)
	instrumentRecovery := instrument.NewRecovery(instruments)
	store, err := journal.Open(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	system := &System{
		Site: observatory, Nights: nights, Registry: registry, Resolver: resolver, CoordinateRefs: coordinateRefs,
		Mount: mountController, MountReference: mountReference, Pose: pose, Resources: resources,
		Guider: guiderWorker, Calibration: calibration, Tracking: trackingManager, TrackingRecovery: trackingRecovery,
		Dome: domeController, DomeReferences: domeReferences, DomePlanner: domePlanner, DomeDriver: domeDriver,
		WeatherSampler: weatherSampler, WeatherEvaluator: weatherEvaluator, Safing: safingSequence,
		Instruments: instruments, InstrumentRecovery: instrumentRecovery, Journal: store, Operations: journal.NewOperationLog(),
		CableEnvelope: resource.DefaultCableEnvelope(), dataDir: dataDir,
	}
	system.Router = system.routes()
	system.record("system.started", uuid.NewString(), map[string]any{"data_dir": dataDir})
	return system, nil
}

func (system *System) record(kind string, revision string, data map[string]any) {
	_ = system.Journal.Append(model.NewEvent(kind, revision, data))
}

func (system *System) Shutdown(ctx context.Context) error {
	if session, ok := system.Tracking.Current(); ok {
		_, _ = system.Tracking.Cancel(session.ID, "server shutdown")
	}
	snapshot := map[string]any{"mount": system.Mount.State(), "dome": system.Dome.State(), "night": system.Nights.Current()}
	_, err := journal.WriteSnapshot(filepath.Join(system.dataDir, "snapshot.json"), uuid.NewString(), snapshot)
	return err
}
