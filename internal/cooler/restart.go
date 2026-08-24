package cooler

import (
	"path/filepath"
	"time"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// RestartRecord marks the last restart of a cooler.
type RestartRecord struct {
	VehicleID   string        `json:"vehicle_id"`
	RestartedAt time.Time     `json:"restarted_at"`
	Warmup      time.Duration `json:"warmup"`
}

// RestartTracker remembers cooler restarts so the temperature verdict can
// treat the cold-start phase separately from steady state.
type RestartTracker struct {
	root   *store.Root
	clock  temp.Clock
	warmup time.Duration
}

// NewRestartTracker returns a tracker with the given warm-up window.
func NewRestartTracker(root *store.Root, clock temp.Clock, warmup time.Duration) *RestartTracker {
	return &RestartTracker{root: root, clock: clock, warmup: warmup}
}

// Restart records a cooler restart at at.
func (r *RestartTracker) Restart(vehicleID string, at time.Time) error {
	record := RestartRecord{
		VehicleID:   vehicleID,
		RestartedAt: at,
		Warmup:      r.warmup,
	}
	return r.root.WriteJSON(filepath.Join("restart", vehicleID+".json"), record)
}

// ColdStart reports whether the vehicle is still in the post-restart warm-up
// phase at at.
func (r *RestartTracker) ColdStart(vehicleID string, at time.Time) bool {
	var record RestartRecord
	if err := r.root.ReadJSON(filepath.Join("restart", vehicleID+".json"), &record); err != nil {
		return false
	}
	return at.Sub(record.RestartedAt) < record.Warmup
}
