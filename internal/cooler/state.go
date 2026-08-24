package cooler

import (
	"fmt"
	"path/filepath"
	"time"

	"coldchain/internal/audit"
	"coldchain/internal/store"
	"coldchain/internal/temp"
	"coldchain/internal/vehicle"
)

// Mode is the refrigeration unit state.
type Mode int

const (
	// ModeCooling means the compressor is running.
	ModeCooling Mode = iota
	// ModeDefrost means the evaporator is defrosting.
	ModeDefrost
	// ModeStandby means the unit is idle.
	ModeStandby
)

// State is the persisted cooler mode of a vehicle.
type State struct {
	VehicleID string    `json:"vehicle_id"`
	Mode      Mode      `json:"mode"`
	Since     time.Time `json:"since"`
}

// Service controls cooler modes and failover.
type Service struct {
	root     *store.Root
	clock    temp.Clock
	vehicles *vehicle.Service
	audits   *audit.Service
}

// NewService returns the cooler service.
func NewService(root *store.Root, clock temp.Clock, vehicles *vehicle.Service, audits *audit.Service) *Service {
	return &Service{root: root, clock: clock, vehicles: vehicles, audits: audits}
}

var coolerTransitions = map[Mode]map[Mode]bool{
	ModeCooling: {ModeDefrost: true, ModeStandby: true},
	ModeDefrost: {ModeCooling: true, ModeStandby: true},
	ModeStandby: {ModeCooling: true, ModeDefrost: true},
}

func validateModeTransition(from, to Mode) error {
	if from == to {
		return fmt.Errorf("cooler: mode %d is already current", from)
	}
	if !coolerTransitions[from][to] {
		return fmt.Errorf("cooler: illegal mode transition %d -> %d", from, to)
	}
	return nil
}

// Current returns the persisted mode of a vehicle (cooling by default).
func (s *Service) Current(vehicleID string) (State, error) {
	var state State
	if err := s.root.ReadJSON(filepath.Join("cooler", vehicleID+".json"), &state); err != nil {
		if store.IsNotFound(err) {
			return State{VehicleID: vehicleID, Mode: ModeCooling, Since: s.clock.Now()}, nil
		}
		return State{}, err
	}
	return state, nil
}

// SetMode applies a validated mode transition.
func (s *Service) SetMode(vehicleID string, mode Mode) (State, error) {
	current, err := s.Current(vehicleID)
	if err != nil {
		return State{}, err
	}
	if err := validateModeTransition(current.Mode, mode); err != nil {
		return State{}, err
	}
	next := State{VehicleID: vehicleID, Mode: mode, Since: s.clock.Now()}
	if err := s.root.WriteJSON(filepath.Join("cooler", vehicleID+".json"), next); err != nil {
		return State{}, err
	}
	if _, err := s.audits.Record(audit.EventTypeCooler, vehicleID, fmt.Sprintf("cooler mode -> %d", mode)); err != nil {
		return State{}, err
	}
	return next, nil
}
