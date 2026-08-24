package vehicle

import (
	"fmt"
)

// State is the operational state of a vehicle.
type State string

const (
	// StateReady means the vehicle is available for loading.
	StateReady State = "ready"
	// StateMaintenance means the vehicle is in the workshop.
	StateMaintenance State = "maintenance"
	// StateOutOfService means the vehicle is retired or offline.
	StateOutOfService State = "out-of-service"
)

// transitions defines legal state migrations.
var transitions = map[State]map[State]bool{
	StateReady: {
		StateMaintenance:  true,
		StateOutOfService: true,
	},
	StateMaintenance: {
		StateReady: true,
	},
	StateOutOfService: {},
}

// validateTransition rejects illegal state migrations.
func validateTransition(from, to State) error {
	if from == to {
		return fmt.Errorf("vehicle: state %q is already current", from)
	}
	next, ok := transitions[from]
	if !ok || !next[to] {
		return fmt.Errorf("vehicle: illegal transition %q -> %q", from, to)
	}
	return nil
}

// SetState applies a validated state change.
func (s *Service) SetState(id string, to State) (Vehicle, error) {
	v, err := s.Get(id)
	if err != nil {
		return Vehicle{}, err
	}
	if err := validateTransition(v.State, to); err != nil {
		return Vehicle{}, err
	}
	v.State = to
	if err := s.Save(v); err != nil {
		return Vehicle{}, err
	}
	return v, nil
}

// InService reports whether a vehicle can carry cargo.
func (v Vehicle) InService() bool {
	return v.State == StateReady
}
