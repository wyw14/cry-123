package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (system *System) routes() chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(15 * time.Second))
	router.Get("/healthz", system.health)
	for _, name := range []string{"night", "mount", "dome", "instruments"} {
		pageName := name
		router.Get("/"+pageName, func(writer http.ResponseWriter, request *http.Request) {
			system.page(writer, request, pageName)
		})
	}
	router.Route("/api", func(api chi.Router) {
		api.Get("/night", system.nightStatus)
		api.Post("/night/start", system.startNight)
		api.Post("/night/close", system.closeNight)
		api.Get("/system", system.systemStatus)
		api.Post("/site", system.updateSite)
		api.Post("/ephemeris/resolve", system.resolveTarget)
		api.Post("/guider/frame", system.processGuiderFrame)
		api.Get("/mount", system.mountStatus)
		api.Post("/mount/slew", system.slewMount)
		api.Post("/mount/park", system.parkMount)
		api.Post("/mount/feedback", system.mountFeedback)
		api.Post("/mount/flip", system.flipMount)
		api.Post("/mount/pose", system.updateMountPose)
		api.Post("/mount/reference", system.restoreMountReference)
		api.Post("/mount/stop", system.stopMount)
		api.Get("/tracking", system.trackingStatus)
		api.Post("/tracking/start", system.startTracking)
		api.Post("/tracking/cancel", system.cancelTracking)
		api.Post("/tracking/complete", system.completeTracking)
		api.Post("/tracking/timeline", system.timelineStatus)
		api.Get("/dome", system.domeStatus)
		api.Post("/dome/open", system.openDome)
		api.Post("/dome/close", system.closeDome)
		api.Post("/dome/home", system.rehomeDome)
		api.Post("/dome/feedback", system.domeFeedback)
		api.Post("/dome/latch-confirmation", system.setDomeLatchConfirmation)
		api.Post("/dome/release", system.releaseDome)
		api.Get("/dome/home/{revision}", system.domeHomeReference)
		api.Get("/weather", system.weatherStatus)
		api.Post("/weather/sample", system.sampleWeather)
		api.Post("/weather/policy", system.updateWeatherPolicy)
		api.Get("/instruments", system.instrumentStatus)
		api.Post("/instruments/change", system.beginInstrumentChange)
		api.Post("/instruments/advance", system.advanceInstrumentChange)
		api.Post("/instruments/prepare", system.prepareInstrumentChange)
		api.Post("/instruments/continue", system.continueInstrumentChange)
		api.Post("/instruments/abort", system.abortInstrumentChange)
		api.Post("/instruments/restore", system.restoreInstrumentChange)
		api.Get("/journal", system.journalStatus)
		api.Get("/snapshot", system.snapshotStatus)
		api.Post("/recovery", system.recoverSystem)
	})
	return router
}

func (system *System) Handler() http.Handler {
	return system.Router
}
