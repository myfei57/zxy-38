package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// API wires the HTTP surface of the platform.
type API struct {
	deps Deps
}

// NewAPI returns an API over the given dependencies.
func NewAPI(deps Deps) *API {
	return &API{deps: deps}
}

// Router builds the chi router with every route of the platform.
func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Get("/healthz", a.handleHealth)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/namespaces", func(r chi.Router) {
			r.Post("/", a.handleCreateNamespace)
			r.Get("/", a.handleListNamespaces)
			r.Put("/{namespaceID}", a.handleRenameNamespace)
			r.Post("/{namespaceID}/zones", a.handleAddZone)
		})
		r.Route("/zones", func(r chi.Router) {
			r.Get("/", a.handleListZones)
			r.Put("/{zoneID}", a.handleUpdateZoneBand)
		})
		r.Route("/vehicles", func(r chi.Router) {
			r.Post("/", a.handleRegisterVehicle)
			r.Get("/", a.handleListVehicles)
			r.Get("/{vehicleID}", a.handleGetVehicle)
			r.Post("/{vehicleID}/state", a.handleSetVehicleState)
			r.Get("/{vehicleID}/coolers", a.handleListCoolers)
			r.Get("/{vehicleID}/coolers/primary", a.handleCoolerPrimary)
			r.Post("/{vehicleID}/coolers", a.handleRegisterCooler)
			r.Post("/{vehicleID}/coolers/{coolerID}/toggle", a.handleToggleCooler)
			r.Get("/{vehicleID}/cooler/history", a.handleCoolerHistory)
			r.Post("/{vehicleID}/cooler/command", a.handleCoolerCommand)
			r.Get("/{vehicleID}/cooler/duty", a.handleDutyDecision)
			r.Get("/{vehicleID}/cooler/defrost", a.handleDefrostDecision)
			r.Post("/{vehicleID}/cooler/restart", a.handleCoolerRestart)
			r.Post("/{vehicleID}/cooler/failover", a.handleCoolerFailover)
			r.Get("/{vehicleID}/readings", a.handleListReadings)
			r.Get("/{vehicleID}/curve", a.handleCurve)
			r.Get("/{vehicleID}/manifest", a.handleManifest)
			r.Get("/{vehicleID}/tasks", a.handleVehicleTasks)
			r.Get("/{vehicleID}/qualify", a.handleQualify)
		})
		r.Route("/cargo", func(r chi.Router) {
			r.Post("/", a.handleLoadCargo)
			r.Get("/", a.handleListCargo)
			r.Post("/{cargoID}/move", a.handleMoveCargo)
		})
		r.Route("/tasks", func(r chi.Router) {
			r.Post("/", a.handleCreateTask)
			r.Get("/", a.handleListTasks)
			r.Get("/{taskID}", a.handleGetTask)
			r.Post("/{taskID}/start", a.handleStartTask)
			r.Post("/{taskID}/arrive", a.handleArriveTask)
			r.Post("/{taskID}/checkpoints", a.handleCheckIn)
			r.Get("/{taskID}/progress", a.handleTaskProgress)
			r.Post("/{taskID}/order/reset", a.handleOrderReset)
			r.Post("/{taskID}/handover", a.handleHandover)
			r.Get("/{taskID}/correlate", a.handleCorrelate)
		})
		r.Route("/samples", func(r chi.Router) {
			r.Post("/", a.handleSample)
		})
		r.Route("/alerts", func(r chi.Router) {
			r.Get("/", a.handleListAlerts)
			r.Post("/prune", a.handlePruneAlerts)
			r.Post("/{alertID}/retry", a.handleRetryAlert)
		})
		r.Route("/audits", func(r chi.Router) {
			r.Get("/", a.handleListAudits)
		})
		r.Route("/handovers", func(r chi.Router) {
			r.Get("/", a.handleListHandovers)
		})
		r.Route("/quota", func(r chi.Router) {
			r.Get("/{vehicleID}", a.handleQuota)
			r.Delete("/{vehicleID}/days/{day}", a.handleResetQuotaDay)
		})
		r.Route("/log", func(r chi.Router) {
			r.Delete("/epochs/{epoch}", a.handleRemoveEpoch)
			r.Get("/epochs/{epoch}/attribution", a.handleEpochAttribution)
			r.Post("/rollover", a.handleRollover)
		})
		r.Get("/vehicles/{vehicleID}/gapfill", a.handleGapFill)
		r.Get("/dashboard", a.handleDashboard)
	})
	return r
}
