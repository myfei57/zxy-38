package vehicle

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Cooler is a registered refrigeration unit mounted on a vehicle.
type Cooler struct {
	ID         string    `json:"id"`
	VehicleID  string    `json:"vehicle_id"`
	Model      string    `json:"model"`
	Serial     string    `json:"serial"`
	Enabled    bool      `json:"enabled"`
	AssignedAt time.Time `json:"assigned_at"`
}

// RegisterCooler attaches a cooler to a vehicle.
func (s *Service) RegisterCooler(vehicleID, model, serial string) (Cooler, error) {
	if _, err := s.Get(vehicleID); err != nil {
		return Cooler{}, err
	}
	if model == "" || serial == "" {
		return Cooler{}, fmt.Errorf("vehicle: cooler model and serial are required")
	}
	c := Cooler{
		ID:         uuid.NewString(),
		VehicleID:  vehicleID,
		Model:      model,
		Serial:     serial,
		Enabled:    true,
		AssignedAt: s.clock.Now(),
	}
	if err := s.root.WriteJSON(filepath.Join("coolers", c.ID+".json"), c); err != nil {
		return Cooler{}, err
	}
	return c, nil
}

// Cooler returns one cooler by id.
func (s *Service) Cooler(id string) (Cooler, error) {
	var c Cooler
	if err := s.root.ReadJSON(filepath.Join("coolers", id+".json"), &c); err != nil {
		return Cooler{}, err
	}
	return c, nil
}

// Coolers lists the coolers mounted on a vehicle.
func (s *Service) Coolers(vehicleID string) ([]Cooler, error) {
	names, err := s.root.ListDir(filepath.Join("coolers"))
	if err != nil {
		return nil, err
	}
	result := make([]Cooler, 0, len(names))
	for _, name := range names {
		var c Cooler
		if err := s.root.ReadJSON(filepath.Join("coolers", name), &c); err != nil {
			return nil, err
		}
		if c.VehicleID == vehicleID {
			result = append(result, c)
		}
	}
	return result, nil
}

// SetCoolerEnabled enables or disables a cooler.
func (s *Service) SetCoolerEnabled(id string, enabled bool) (Cooler, error) {
	c, err := s.Cooler(id)
	if err != nil {
		return Cooler{}, err
	}
	c.Enabled = enabled
	if err := s.root.WriteJSON(filepath.Join("coolers", c.ID+".json"), c); err != nil {
		return Cooler{}, err
	}
	return c, nil
}

// SaveCooler persists a cooler after a state change.
func (s *Service) SaveCooler(c Cooler) error {
	return s.root.WriteJSON(filepath.Join("coolers", c.ID+".json"), c)
}
