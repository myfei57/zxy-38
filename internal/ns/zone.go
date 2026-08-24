package ns

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Zone is a temperature-controlled area inside a namespace. It carries the
// acceptable temperature band used by cargo loading and handover checks.
type Zone struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Name        string    `json:"name"`
	MinTemp     float64   `json:"min_temp"`
	MaxTemp     float64   `json:"max_temp"`
	CreatedAt   time.Time `json:"created_at"`
}

// AddZone creates a zone with a temperature band inside a namespace.
func (r *Registry) AddZone(namespaceID, name string, minTemp, maxTemp float64) (Zone, error) {
	if name == "" {
		return Zone{}, fmt.Errorf("ns: zone name is empty")
	}
	if minTemp > maxTemp {
		return Zone{}, fmt.Errorf("ns: zone band min %v exceeds max %v", minTemp, maxTemp)
	}
	if _, err := r.Namespace(namespaceID); err != nil {
		return Zone{}, err
	}
	zone := Zone{
		ID:          uuid.NewString(),
		NamespaceID: namespaceID,
		Name:        name,
		MinTemp:     minTemp,
		MaxTemp:     maxTemp,
		CreatedAt:   r.clock.Now(),
	}
	if err := r.root.WriteJSON(filepath.Join("ns", "zones", zone.ID+".json"), zone); err != nil {
		return Zone{}, err
	}
	return zone, nil
}

// Zone returns one zone by id.
func (r *Registry) Zone(id string) (Zone, error) {
	var zone Zone
	if err := r.root.ReadJSON(filepath.Join("ns", "zones", id+".json"), &zone); err != nil {
		return Zone{}, err
	}
	return zone, nil
}

// Zones lists the zones of a namespace.
func (r *Registry) Zones(namespaceID string) ([]Zone, error) {
	names, err := r.root.ListDir(filepath.Join("ns", "zones"))
	if err != nil {
		return nil, err
	}
	result := make([]Zone, 0, len(names))
	for _, name := range names {
		var zone Zone
		if err := r.root.ReadJSON(filepath.Join("ns", "zones", name), &zone); err != nil {
			return nil, err
		}
		if zone.NamespaceID == namespaceID {
			result = append(result, zone)
		}
	}
	return result, nil
}

// UpdateBand adjusts the temperature band of an existing zone.
func (r *Registry) UpdateBand(id string, minTemp, maxTemp float64) (Zone, error) {
	zone, err := r.Zone(id)
	if err != nil {
		return Zone{}, err
	}
	if minTemp > maxTemp {
		return Zone{}, fmt.Errorf("ns: zone band min %v exceeds max %v", minTemp, maxTemp)
	}
	zone.MinTemp = minTemp
	zone.MaxTemp = maxTemp
	if err := r.root.WriteJSON(filepath.Join("ns", "zones", zone.ID+".json"), zone); err != nil {
		return Zone{}, err
	}
	return zone, nil
}
