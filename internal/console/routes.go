package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) buildRouter() *chi.Mux {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(middleware.RealIP)
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pages/turbine.html", http.StatusFound)
	})
	router.Get("/turbine", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pages/turbine.html", http.StatusFound)
	})
	router.Get("/grid", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pages/grid.html", http.StatusFound)
	})
	router.Get("/seal", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pages/seal.html", http.StatusFound)
	})
	router.Get("/alarms", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pages/alarms.html", http.StatusFound)
	})
	for _, name := range pageFiles {
		router.Get(pagePath(name), s.pageHandler(name))
	}
	fileServer := http.FileServer(http.Dir("web"))
	router.Handle("/pages/*", http.StripPrefix("/pages/", fileServer))
	router.Handle("/web/*", http.StripPrefix("/web/", fileServer))
	router.Route("/api", func(api chi.Router) {
		api.Get("/health", s.health)
		api.Get("/units", s.listUnits)
		api.Get("/units/{id}/state", s.unitState)
		api.Get("/units/{id}/readiness", s.unitReadiness)
		api.Get("/units/{id}/detail", s.unitDetail)
		api.Get("/units/{id}/events", s.unitEvents)
		api.Post("/units/{id}/start", s.startUnit)
		api.Post("/units/{id}/stop", s.stopUnit)
		api.Post("/units/{id}/shed", s.shedUnit)
		api.Post("/units/{id}/trip", s.tripUnit)
		api.Post("/units/{id}/manual-stop", s.manualStop)
		api.Post("/units/{id}/grid-trip", s.gridTrip)
		api.Post("/units/{id}/dispatch", s.dispatchUnit)
		api.Post("/units/{id}/recalibrate", s.recalibrateUnit)
		api.Post("/units/{id}/adjust", s.adjustUnit)
		api.Post("/units/{id}/gain/reset", s.resetGain)
		api.Post("/units/{id}/vane", s.vaneControl)
		api.Post("/units/{id}/telemetry", s.telemetry)
		api.Post("/units/{id}/dust/latch", s.dustLatch)
		api.Post("/units/{id}/dust/blowback", s.dustBlowback)
		api.Post("/units/{id}/dust/recover", s.dustRecover)
		api.Post("/units/{id}/bypass/latch", s.bypassLatch)
		api.Post("/units/{id}/bypass/recover", s.bypassRecover)
		api.Post("/units/{id}/alarms/clear", s.clearAlarms)
		api.Post("/units/{id}/events/clear", s.clearEvents)
		api.Get("/alarms", s.listAlarms)
		api.Get("/audit/kinds", s.auditKinds)
		api.Get("/store/snapshot", s.storeSnapshot)
		api.Post("/admin/backup", s.backup)
	})
	return router
}
