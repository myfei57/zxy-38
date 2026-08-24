package temp

import (
	"fmt"
	"time"

	"coldchain/internal/store"
)

// Reading is one temperature sample of a vehicle.
type Reading struct {
	ID        string    `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	CargoID   string    `json:"cargo_id"`
	Temp      float64   `json:"temp"`
	At        time.Time `json:"at"`
}

// Series persists and reads temperature readings through the file store.
type Series struct {
	root  *store.Root
	clock Clock
	dir   *store.ReadingDir
}

// NewSeries returns a Series bound to root.
func NewSeries(root *store.Root, clock Clock) *Series {
	return &Series{root: root, clock: clock, dir: store.NewReadingDir(root)}
}

// Append persists a reading and returns it with a generated ID if missing.
func (s *Series) Append(r Reading) (Reading, error) {
	if r.ID == "" {
		r.ID = newID("rd")
	}
	if r.At.IsZero() {
		r.At = s.clock.Now()
	}
	if r.VehicleID == "" {
		return Reading{}, fmt.Errorf("temp: reading has no vehicle")
	}
	record := store.ReadingRecord{
		ID:        r.ID,
		VehicleID: r.VehicleID,
		CargoID:   r.CargoID,
		Temp:      r.Temp,
		At:        r.At,
	}
	if err := s.dir.Write(record); err != nil {
		return Reading{}, err
	}
	return r, nil
}

// Last returns the newest reading of a vehicle.
func (s *Series) Last(vehicleID string) (Reading, bool, error) {
	record, ok, err := s.dir.Last(vehicleID)
	if err != nil {
		return Reading{}, false, err
	}
	if !ok {
		return Reading{}, false, nil
	}
	return fromRecord(record), true, nil
}

// All returns every reading of a vehicle in time order.
func (s *Series) All(vehicleID string) ([]Reading, error) {
	records, err := s.dir.All(vehicleID)
	if err != nil {
		return nil, err
	}
	readings := make([]Reading, 0, len(records))
	for _, record := range records {
		readings = append(readings, fromRecord(record))
	}
	return readings, nil
}

// Range returns the readings of a vehicle inside [from, to].
func (s *Series) Range(vehicleID string, from, to time.Time) ([]Reading, error) {
	all, err := s.All(vehicleID)
	if err != nil {
		return nil, err
	}
	result := make([]Reading, 0, len(all))
	for _, reading := range all {
		if !reading.At.Before(from) && !reading.At.After(to) {
			result = append(result, reading)
		}
	}
	return result, nil
}

func fromRecord(record store.ReadingRecord) Reading {
	return Reading{
		ID:        record.ID,
		VehicleID: record.VehicleID,
		CargoID:   record.CargoID,
		Temp:      record.Temp,
		At:        record.At,
	}
}
