package cargo

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Cargo is one temperature-sensitive shipment loaded on a vehicle.
type Cargo struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	VehicleID string    `json:"vehicle_id"`
	TaskID    string    `json:"task_id"`
	ZoneID    string    `json:"zone_id"`
	MinTemp   float64   `json:"min_temp"`
	MaxTemp   float64   `json:"max_temp"`
	LoadSeq   int       `json:"load_seq"`
	LoadedAt  time.Time `json:"loaded_at"`
}

// TempRange is the acceptable temperature band of a cargo.
type TempRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// Load registers a cargo on a vehicle and assigns the next load sequence
// number so the loading manifest keeps a stable order.
func (s *Service) Load(name, vehicleID, taskID, zoneID string, band TempRange) (Cargo, error) {
	if name == "" {
		return Cargo{}, fmt.Errorf("cargo: name is empty")
	}
	zone, err := s.namespaces.Zone(zoneID)
	if err != nil {
		return Cargo{}, fmt.Errorf("cargo: zone: %w", err)
	}
	if err := ValidateBand(band); err != nil {
		return Cargo{}, err
	}
	if !Compatible(band, zone) {
		return Cargo{}, fmt.Errorf("cargo: band %v..%v outside zone %v..%v", band.Min, band.Max, zone.MinTemp, zone.MaxTemp)
	}
	next, err := s.nextLoadSeq(vehicleID)
	if err != nil {
		return Cargo{}, err
	}
	c := Cargo{
		ID:        uuid.NewString(),
		Name:      name,
		VehicleID: vehicleID,
		TaskID:    taskID,
		ZoneID:    zoneID,
		MinTemp:   band.Min,
		MaxTemp:   band.Max,
		LoadSeq:   next,
		LoadedAt:  s.clock.Now(),
	}
	if err := s.root.WriteJSON(filepath.Join("cargo", c.ID+".json"), c); err != nil {
		return Cargo{}, err
	}
	return c, nil
}

// Get returns one cargo by id.
func (s *Service) Get(id string) (Cargo, error) {
	var c Cargo
	if err := s.root.ReadJSON(filepath.Join("cargo", id+".json"), &c); err != nil {
		return Cargo{}, err
	}
	return c, nil
}

// Range returns the temperature band of a cargo.
func (s *Service) Range(cargoID string) (TempRange, error) {
	c, err := s.Get(cargoID)
	if err != nil {
		return TempRange{}, err
	}
	return TempRange{Min: c.MinTemp, Max: c.MaxTemp}, nil
}

func (s *Service) nextLoadSeq(vehicleID string) (int, error) {
	items, err := s.List(vehicleID)
	if err != nil {
		return 0, err
	}
	next := 1
	for _, item := range items {
		if item.LoadSeq >= next {
			next = item.LoadSeq + 1
		}
	}
	return next, nil
}
