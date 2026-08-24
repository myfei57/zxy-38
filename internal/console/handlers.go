package console

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"coldchain/internal/alert"
	"coldchain/internal/audit"
	"coldchain/internal/cargo"
	"coldchain/internal/cooler"
	"coldchain/internal/handover"
	"coldchain/internal/quota"
	"coldchain/internal/temp"
	"coldchain/internal/vehicle"
)

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "coldchain"})
}

// --- namespaces and zones ---

func (a *API) handleCreateNamespace(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ns, err := a.deps.Namespaces.CreateNamespace(in.Name)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, ns)
}

func (a *API) handleListNamespaces(w http.ResponseWriter, r *http.Request) {
	items, err := a.deps.Namespaces.Namespaces()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) handleRenameNamespace(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ns, err := a.deps.Namespaces.Rename(chi.URLParam(r, "namespaceID"), in.Name)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ns)
}

func (a *API) handleAddZone(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name    string  `json:"name"`
		MinTemp float64 `json:"min_temp"`
		MaxTemp float64 `json:"max_temp"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	zone, err := a.deps.Namespaces.AddZone(chi.URLParam(r, "namespaceID"), in.Name, in.MinTemp, in.MaxTemp)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, zone)
}

func (a *API) handleListZones(w http.ResponseWriter, r *http.Request) {
	namespaceID := r.URL.Query().Get("namespace_id")
	items, err := a.deps.Namespaces.Zones(namespaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) handleUpdateZoneBand(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MinTemp float64 `json:"min_temp"`
		MaxTemp float64 `json:"max_temp"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	zone, err := a.deps.Namespaces.UpdateBand(chi.URLParam(r, "zoneID"), in.MinTemp, in.MaxTemp)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, zone)
}

// --- vehicles and coolers ---

func (a *API) handleRegisterVehicle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Plate       string `json:"plate"`
		NamespaceID string `json:"namespace_id"`
		ZoneID      string `json:"zone_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	v, err := a.deps.Vehicles.Register(in.Plate, in.NamespaceID, in.ZoneID)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (a *API) handleSetVehicleState(w http.ResponseWriter, r *http.Request) {
	var in struct {
		State vehicle.State `json:"state"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	v, err := a.deps.Vehicles.SetState(chi.URLParam(r, "vehicleID"), in.State)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *API) handleListVehicles(w http.ResponseWriter, r *http.Request) {
	zoneID := r.URL.Query().Get("zone_id")
	var err error
	var vehicles []vehicle.Vehicle
	if zoneID != "" {
		vehicles, err = a.deps.Vehicles.ByZone(zoneID)
	} else {
		vehicles, err = a.deps.Vehicles.List()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, vehicles)
}

func (a *API) handleGetVehicle(w http.ResponseWriter, r *http.Request) {
	v, err := a.deps.Vehicles.Get(chi.URLParam(r, "vehicleID"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *API) handleListCoolers(w http.ResponseWriter, r *http.Request) {
	coolers, err := a.deps.Vehicles.Coolers(chi.URLParam(r, "vehicleID"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, coolers)
}

func (a *API) handleRegisterCooler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Model  string `json:"model"`
		Serial string `json:"serial"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := a.deps.Vehicles.RegisterCooler(chi.URLParam(r, "vehicleID"), in.Model, in.Serial)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) handleToggleCooler(w http.ResponseWriter, r *http.Request) {
	coolerID := chi.URLParam(r, "coolerID")
	c, err := a.deps.Vehicles.Cooler(coolerID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	updated, err := a.deps.Vehicles.SetCoolerEnabled(coolerID, !c.Enabled)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) handleCoolerHistory(w http.ResponseWriter, r *http.Request) {
	history, err := a.deps.Cooler.CommandHistory(chi.URLParam(r, "vehicleID"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func (a *API) handleCoolerCommand(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Command cooler.Command `json:"command"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	state, err := a.deps.Cooler.ApplyCommand(chi.URLParam(r, "vehicleID"), in.Command)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *API) handleDutyDecision(w http.ResponseWriter, r *http.Request) {
	decision := a.deps.Duty.Decision(a.deps.Clock.Now())
	cycleIndex := temp.CycleIndex(a.deps.Clock.Now(), a.deps.Duty.Cycle())
	writeJSON(w, http.StatusOK, map[string]any{
		"decision":    decision,
		"cycle_index": cycleIndex,
		"cycle":       a.deps.Duty.Cycle().String(),
	})
}

func (a *API) handleDefrostDecision(w http.ResponseWriter, r *http.Request) {
	decision := a.deps.Defrost.Evaluate(a.deps.Clock.Now())
	writeJSON(w, http.StatusOK, map[string]any{"decision": decision})
}

func (a *API) handleCoolerRestart(w http.ResponseWriter, r *http.Request) {
	if err := a.deps.Restart.Restart(chi.URLParam(r, "vehicleID"), a.deps.Clock.Now()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restarted"})
}

func (a *API) handleCoolerFailover(w http.ResponseWriter, r *http.Request) {
	state, err := a.deps.Cooler.Failover(chi.URLParam(r, "vehicleID"), a.deps.Alerts)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (a *API) handleListReadings(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	fromRaw := r.URL.Query().Get("from")
	toRaw := r.URL.Query().Get("to")
	var readings []temp.Reading
	var err error
	if fromRaw != "" || toRaw != "" {
		var from, to time.Time
		if fromRaw != "" {
			from, err = time.Parse(time.RFC3339, fromRaw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid from")
				return
			}
		}
		if toRaw != "" {
			to, err = time.Parse(time.RFC3339, toRaw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid to")
				return
			}
		} else {
			to = a.deps.Clock.Now()
		}
		readings, err = a.deps.Series.Range(vehicleID, from, to)
	} else {
		readings, err = a.deps.Series.All(vehicleID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(readings), "readings": readings})
}

func (a *API) handleCoolerPrimary(w http.ResponseWriter, r *http.Request) {
	c, ok, err := a.deps.Vehicles.EnabledCooler(chi.URLParam(r, "vehicleID"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "no enabled cooler")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *API) handleCurve(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	readings, err := a.deps.Series.All(vehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	curve := temp.BuildCurve(vehicleID, readings)
	response := map[string]any{"curve": curve}
	if minRaw, maxRaw := r.URL.Query().Get("min"), r.URL.Query().Get("max"); minRaw != "" && maxRaw != "" {
		minValue, minErr := strconv.ParseFloat(minRaw, 64)
		maxValue, maxErr := strconv.ParseFloat(maxRaw, 64)
		if minErr == nil && maxErr == nil {
			response["exceeds_band"] = curve.ExceedsBand(minValue, maxValue)
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *API) handleManifest(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	manifest, err := a.deps.Cargo.List(vehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	count, minSeq, maxSeq, err := a.deps.Cargo.LoadSummary(vehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"manifest": manifest,
		"count":    count,
		"min_seq":  minSeq,
		"max_seq":  maxSeq,
	})
}

func (a *API) handleVehicleTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.deps.Tasks.UnloadedTasks(chi.URLParam(r, "vehicleID"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (a *API) handleQualify(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	cargoID := r.URL.Query().Get("cargo_id")
	band, err := a.deps.Cargo.Range(cargoID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	reading, ok, err := a.deps.Series.Last(vehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "no readings")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reading": reading,
		"verdict": alert.Qualify(reading, band.Min, band.Max),
	})
}

// --- cargo ---

func (a *API) handleLoadCargo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name      string  `json:"name"`
		VehicleID string  `json:"vehicle_id"`
		TaskID    string  `json:"task_id"`
		ZoneID    string  `json:"zone_id"`
		MinTemp   float64 `json:"min_temp"`
		MaxTemp   float64 `json:"max_temp"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	v, err := a.deps.Vehicles.Get(in.VehicleID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if !v.InService() {
		writeError(w, http.StatusConflict, "vehicle not in service")
		return
	}
	c, err := a.deps.Cargo.Load(in.Name, in.VehicleID, in.TaskID, in.ZoneID, cargo.TempRange{Min: in.MinTemp, Max: in.MaxTemp})
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) handleListCargo(w http.ResponseWriter, r *http.Request) {
	vehicleID := r.URL.Query().Get("vehicle_id")
	items, err := a.deps.Cargo.List(vehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) handleMoveCargo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TaskID string `json:"task_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := a.deps.Cargo.Move(chi.URLParam(r, "cargoID"), in.TaskID)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// --- tasks and checkpoints ---

func (a *API) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		VehicleID string   `json:"vehicle_id"`
		StopIDs   []string `json:"stop_ids"`
		CargoIDs  []string `json:"cargo_ids"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := a.deps.Tasks.Create(in.VehicleID, in.StopIDs, in.CargoIDs)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) handleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.deps.Tasks.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (a *API) handleGetTask(w http.ResponseWriter, r *http.Request) {
	t, err := a.deps.Tasks.Get(chi.URLParam(r, "taskID"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	manifest, err := a.deps.Cargo.ByIDs(t.VehicleID, t.CargoIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"task": t, "cargo": manifest})
}

func (a *API) handleStartTask(w http.ResponseWriter, r *http.Request) {
	t, err := a.deps.Tasks.Start(chi.URLParam(r, "taskID"))
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *API) handleArriveTask(w http.ResponseWriter, r *http.Request) {
	t, err := a.deps.Tasks.Arrive(chi.URLParam(r, "taskID"))
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *API) handleCheckIn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StopID string `json:"stop_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	record, err := a.deps.Checkpoints.CheckIn(chi.URLParam(r, "taskID"), in.StopID)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

func (a *API) handleTaskProgress(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	t, err := a.deps.Tasks.Get(taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	order := handover.NewStopOrder(a.deps.Root, taskID, t.Plan.StopIDs)
	covered, err := a.deps.Checkpoints.Covered(taskID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"expected":      order.Expected(),
		"visited":       order.Visited(),
		"complete":      order.Complete(),
		"covered_index": covered,
	})
}

func (a *API) handleOrderReset(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	t, err := a.deps.Tasks.Get(taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	order := handover.NewStopOrder(a.deps.Root, taskID, t.Plan.StopIDs)
	if err := order.Reset(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
}

func (a *API) handleHandover(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	var in struct {
		CargoIDs []string `json:"cargo_ids"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := a.deps.Tasks.Get(taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	h, err := a.deps.Handover.Confirm(taskID, t.VehicleID, in.CargoIDs, a.deps.Cargo, a.deps.Audit)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	manifest, err := a.deps.Cargo.List(t.VehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	receipts := handover.BatchReceipts(manifest, in.CargoIDs, h.ID, taskID, h.ConfirmedAt)
	if err := a.deps.Handover.PersistReceipts(receipts); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := a.deps.Tasks.HandedOver(taskID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"handover": h, "receipts": receipts})
}

func (a *API) handleCorrelate(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	t, err := a.deps.Tasks.Get(taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	readings, err := a.deps.Series.All(t.VehicleID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	points, err := a.deps.Checkpoints.Points(taskID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	segments := temp.Correlate(readings, points)
	covered := temp.CoveredPoints(segments)
	writeJSON(w, http.StatusOK, map[string]any{"segments": segments, "covered": covered})
}

// --- samples, alerts, audit ---

func (a *API) handleSample(w http.ResponseWriter, r *http.Request) {
	var in struct {
		VehicleID string  `json:"vehicle_id"`
		CargoID   string  `json:"cargo_id"`
		Temp      float64 `json:"temp"`
	}
	if err := readJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reading, err := a.deps.Sampler.Sample(in.VehicleID, in.CargoID, in.Temp)
	if err != nil {
		if errors.Is(err, quota.ErrExceeded) {
			writeError(w, http.StatusTooManyRequests, err.Error())
			return
		}
		writeError(w, statusForError(err), err.Error())
		return
	}
	coldStart := a.deps.Restart.ColdStart(in.VehicleID, reading.At)
	raised, raisedNow, err := a.deps.Alerts.Evaluate(reading, a.deps.VerdictPolicy, coldStart, reading.At)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := a.deps.Audit.Record(audit.EventTypeSample, in.VehicleID, fmt.Sprintf("sample %.2f", in.Temp)); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"reading": reading,
		"raised":  raisedNow,
		"alert":   raised,
	})
}

func (a *API) handleListAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := a.deps.Alerts.List(r.URL.Query().Get("vehicle_id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, alerts)
}

func (a *API) handleRetryAlert(w http.ResponseWriter, r *http.Request) {
	attempt, err := a.deps.Retry.Notify(chi.URLParam(r, "alertID"))
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"attempt":      attempt,
		"max_attempts": a.deps.Retry.MaxAttempts(),
	})
}

func (a *API) handlePruneAlerts(w http.ResponseWriter, r *http.Request) {
	pruned, err := a.deps.Alerts.Prune(a.deps.Clock.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"pruned": pruned})
}

func (a *API) handleListAudits(w http.ResponseWriter, r *http.Request) {
	events, err := a.deps.Audit.List(r.URL.Query().Get("entity_id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (a *API) handleListHandovers(w http.ResponseWriter, r *http.Request) {
	items, err := a.deps.Handover.All()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) handleQuota(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	now := a.deps.Clock.Now()
	used, err := a.deps.Quota.Used(vehicleID, now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	remaining, err := a.deps.Quota.Remaining(vehicleID, now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"day":       a.deps.Quota.DayWindow(now).Format("20060102"),
		"used":      used,
		"remaining": remaining,
		"limit":     a.deps.Quota.Limit(),
	})
}

func (a *API) handleResetQuotaDay(w http.ResponseWriter, r *http.Request) {
	day, err := time.Parse("20060102", chi.URLParam(r, "day"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid day")
		return
	}
	if err := a.deps.Quota.ResetDay(chi.URLParam(r, "vehicleID"), day); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
}

func (a *API) handleRemoveEpoch(w http.ResponseWriter, r *http.Request) {
	epoch, err := strconv.Atoi(chi.URLParam(r, "epoch"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid epoch")
		return
	}
	if err := a.deps.Logs.RemoveEpoch(epoch); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"removed": true})
}

func (a *API) handleDashboard(w http.ResponseWriter, r *http.Request) {
	summary, err := a.deps.Audit.Summary()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	alertCount, err := a.deps.Audit.Count(audit.EventTypeAlert, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	epochs, err := a.deps.Logs.Epochs()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	currentEpoch := a.deps.Epochs.Current(a.deps.Clock.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"audit_summary": summary,
		"alert_count":   alertCount,
		"epochs":        epochs,
		"current_epoch": currentEpoch,
		"window":        a.deps.Logs.Window().String(),
		"dedup_window":  a.deps.Alerts.DedupWindow().String(),
	})
}

func (a *API) handleGapFill(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")
	from, err := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from")
		return
	}
	to, err := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid to")
		return
	}
	stepMinutes := 1
	if raw := r.URL.Query().Get("step_minutes"); raw != "" {
		stepMinutes, err = strconv.Atoi(raw)
		if err != nil || stepMinutes <= 0 {
			writeError(w, http.StatusBadRequest, "invalid step_minutes")
			return
		}
	}
	filled, err := a.deps.GapFiller.Fill(vehicleID, from, to, time.Duration(stepMinutes)*time.Minute)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, filled)
}

func (a *API) handleEpochAttribution(w http.ResponseWriter, r *http.Request) {
	epoch, err := strconv.Atoi(chi.URLParam(r, "epoch"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid epoch")
		return
	}
	entries, err := a.deps.Logs.Read(epoch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	attributed := a.deps.Epochs.Attributed(epoch, entries)
	start, end := a.deps.Epochs.SegmentWindow(epoch)
	writeJSON(w, http.StatusOK, map[string]any{
		"epoch":      epoch,
		"window":     []string{start.Format(time.RFC3339), end.Format(time.RFC3339)},
		"entries":    attributed,
		"attributed": len(attributed),
	})
}

func (a *API) handleRollover(w http.ResponseWriter, r *http.Request) {
	epoch, err := a.deps.Epochs.Rollover(a.deps.Clock.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"epoch": epoch})
}
