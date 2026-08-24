package vehicle

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Vehicle is a registered refrigerated truck or insulated container.
type Vehicle struct {
	ID          string    `json:"id"`
	Plate       string    `json:"plate"`
	NamespaceID string    `json:"namespace_id"`
	ZoneID      string    `json:"zone_id"`
	State       State     `json:"state"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Register creates a vehicle in the given namespace and temperature zone.
func (s *Service) Register(plate, namespaceID, zoneID string) (Vehicle, error) {
	if plate == "" {
		return Vehicle{}, fmt.Errorf("vehicle: plate is empty")
	}
	if _, err := s.namespaces.Namespace(namespaceID); err != nil {
		return Vehicle{}, fmt.Errorf("vehicle: namespace: %w", err)
	}
	if _, err := s.namespaces.Zone(zoneID); err != nil {
		return Vehicle{}, fmt.Errorf("vehicle: zone: %w", err)
	}
	now := s.clock.Now()
	v := Vehicle{
		ID:          uuid.NewString(),
		Plate:       plate,
		NamespaceID: namespaceID,
		ZoneID:      zoneID,
		State:       StateReady,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.root.WriteJSON(filepath.Join("vehicles", v.ID+".json"), v); err != nil {
		return Vehicle{}, err
	}
	return v, nil
}

// Get returns one vehicle by id.
func (s *Service) Get(id string) (Vehicle, error) {
	var v Vehicle
	if err := s.root.ReadJSON(filepath.Join("vehicles", id+".json"), &v); err != nil {
		return Vehicle{}, err
	}
	return v, nil
}

// List returns every vehicle.
func (s *Service) List() ([]Vehicle, error) {
	names, err := s.root.ListDir(filepath.Join("vehicles"))
	if err != nil {
		return nil, err
	}
	result := make([]Vehicle, 0, len(names))
	for _, name := range names {
		var v Vehicle
		if err := s.root.ReadJSON(filepath.Join("vehicles", name), &v); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, nil
}

// Save persists a vehicle after a state update.
func (s *Service) Save(v Vehicle) error {
	v.UpdatedAt = s.clock.Now()
	return s.root.WriteJSON(filepath.Join("vehicles", v.ID+".json"), v)
}
