package cooler

import (
	"fmt"

	"coldchain/internal/alert"
)

// Failover switches a vehicle to its backup cooler when the primary unit
// fails. The switch toggles device enabled flags and raises an alert so the
// control room knows the box is running on the spare unit.
func (s *Service) Failover(vehicleID string, alerts *alert.Service) (State, error) {
	coolers, err := s.vehicles.Coolers(vehicleID)
	if err != nil {
		return State{}, err
	}
	var switched bool
	for i := range coolers {
		c := coolers[i]
		if c.Enabled {
			c.Enabled = false
			switched = true
			if err := s.vehicles.SaveCooler(c); err != nil {
				return State{}, err
			}
			break
		}
	}
	for i := range coolers {
		c := coolers[i]
		if !c.Enabled {
			c.Enabled = true
			if err := s.vehicles.SaveCooler(c); err != nil {
				return State{}, err
			}
			switched = true
			break
		}
	}
	if !switched {
		return State{}, fmt.Errorf("cooler: no spare unit for %s", vehicleID)
	}
	if _, err := alerts.Raise(alert.Alert{
		VehicleID: vehicleID,
		Type:      "cooler-failover",
		Message:   "switched to backup cooler",
		At:        s.clock.Now(),
		Severity:  alert.SeverityCritical,
	}); err != nil {
		return State{}, err
	}
	return s.SetMode(vehicleID, ModeCooling)
}
