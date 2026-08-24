package alert

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"coldchain/internal/audit"
	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// Severity classifies an alert.
type Severity int

const (
	// SeverityInfo is a routine notice.
	SeverityInfo Severity = iota
	// SeverityWarning is a recoverable deviation.
	SeverityWarning
	// SeverityCritical requires immediate action.
	SeverityCritical
)

// Alert is one persisted temperature alert.
type Alert struct {
	ID        string    `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	CargoID   string    `json:"cargo_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Temp      float64   `json:"temp"`
	At        time.Time `json:"at"`
	Severity  Severity  `json:"severity"`
}

// Service raises and lists temperature alerts.
type Service struct {
	root   *store.Root
	clock  temp.Clock
	dedup  *Dedup
	audits *audit.Service
}

// NewService returns an alert service with the given dedup window.
func NewService(root *store.Root, clock temp.Clock, dedupWindow time.Duration, audits *audit.Service) *Service {
	return &Service{
		root:   root,
		clock:  clock,
		dedup:  NewDedup(root, clock, dedupWindow),
		audits: audits,
	}
}

// Evaluate classifies a reading, applies the dedup gate and raises an alert
// when a deviation is new.
func (s *Service) Evaluate(r temp.Reading, policy temp.VerdictPolicy, coldStart bool, now time.Time) (Alert, bool, error) {
	verdict := policy.Evaluate(r, coldStart)
	if verdict != temp.VerdictOver && verdict != temp.VerdictUnder {
		return Alert{}, false, nil
	}
	if !s.dedup.ShouldRaise(r, now) {
		return Alert{}, false, nil
	}
	kind := "over-temperature"
	severity := SeverityCritical
	if verdict == temp.VerdictUnder {
		kind = "under-temperature"
		severity = SeverityWarning
	}
	a := Alert{
		ID:        uuid.NewString(),
		VehicleID: r.VehicleID,
		CargoID:   r.CargoID,
		Type:      kind,
		Message:   fmt.Sprintf("%s: %.2f°C", kind, r.Temp),
		Temp:      r.Temp,
		At:        now,
		Severity:  severity,
	}
	raised, err := s.Raise(a)
	if err != nil {
		return Alert{}, false, err
	}
	if err := s.dedup.Record(r, now); err != nil {
		return Alert{}, false, err
	}
	if _, err := s.audits.Record(audit.EventTypeAlert, r.VehicleID, a.Message); err != nil {
		return Alert{}, false, err
	}
	return raised, true, nil
}

// Raise persists an alert unconditionally (used by cooler failover).
func (s *Service) Raise(a Alert) (Alert, error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	if a.At.IsZero() {
		a.At = s.clock.Now()
	}
	if err := s.root.WriteJSON(filepath.Join("alerts", a.ID+".json"), a); err != nil {
		return Alert{}, err
	}
	return a, nil
}

// List returns the alerts of a vehicle.
func (s *Service) List(vehicleID string) ([]Alert, error) {
	names, err := s.root.ListDir(filepath.Join("alerts"))
	if err != nil {
		return nil, err
	}
	result := make([]Alert, 0, len(names))
	for _, name := range names {
		var a Alert
		if err := s.root.ReadJSON(filepath.Join("alerts", name), &a); err != nil {
			return nil, err
		}
		if vehicleID == "" || a.VehicleID == vehicleID {
			result = append(result, a)
		}
	}
	return result, nil
}

// Count returns how many alerts exist for a vehicle.
func (s *Service) Count(vehicleID string) (int, error) {
	alerts, err := s.List(vehicleID)
	if err != nil {
		return 0, err
	}
	return len(alerts), nil
}

// DedupWindow exposes the configured dedup window.
func (s *Service) DedupWindow() time.Duration {
	return s.dedup.Window()
}

// Prune removes expired dedup coverage records.
func (s *Service) Prune(now time.Time) (int, error) {
	return s.dedup.Prune(now)
}
