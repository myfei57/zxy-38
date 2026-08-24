package cooler

import "fmt"

// Command is a driver-issued cooler instruction.
type Command string

const (
	// CommandStart asks the compressor to run.
	CommandStart Command = "start"
	// CommandStop asks the unit to idle.
	CommandStop Command = "stop"
	// CommandDefrost asks the evaporator to defrost.
	CommandDefrost Command = "defrost"
)

// ApplyCommand maps a driver command to a validated mode transition.
func (s *Service) ApplyCommand(vehicleID string, command Command) (State, error) {
	var mode Mode
	switch command {
	case CommandStart:
		mode = ModeCooling
	case CommandStop:
		mode = ModeStandby
	case CommandDefrost:
		mode = ModeDefrost
	default:
		return State{}, fmt.Errorf("cooler: unknown command %q", command)
	}
	return s.SetMode(vehicleID, mode)
}

// CommandHistory returns the mode commands issued to a vehicle.
func (s *Service) CommandHistory(vehicleID string) ([]string, error) {
	events, err := s.audits.List(vehicleID)
	if err != nil {
		return nil, err
	}
	history := make([]string, 0, len(events))
	for _, event := range events {
		if event.Type == "cooler" {
			history = append(history, event.Detail)
		}
	}
	return history, nil
}
