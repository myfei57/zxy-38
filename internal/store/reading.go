package store

import (
	"fmt"
	"path/filepath"
	"sort"
	"time"
)

// ReadingRecord is the persisted form of a temperature reading. The type is
// deliberately owned by store so lower layers never depend on temp.
type ReadingRecord struct {
	ID        string    `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	CargoID   string    `json:"cargo_id"`
	Temp      float64   `json:"temp"`
	At        time.Time `json:"at"`
}

// ReadingDir persists one JSON file per reading under
// readings/vehicle/<vehicleID>/<unixnano>.json. File names sort by time, so
// the directory listing is the chronological series.
type ReadingDir struct {
	root *Root
}

// NewReadingDir returns a ReadingDir bound to root.
func NewReadingDir(root *Root) *ReadingDir {
	return &ReadingDir{root: root}
}

func (d *ReadingDir) file(vehicleID, id string, at time.Time) string {
	return filepath.Join("readings", "vehicle", vehicleID, fmt.Sprintf("%020d-%s.json", at.UnixNano(), id))
}

// Write persists one reading record.
func (d *ReadingDir) Write(r ReadingRecord) error {
	if r.ID == "" {
		return fmt.Errorf("store: reading id is empty")
	}
	if _, err := EnsureSegments(d.root, "readings", "vehicle", r.VehicleID); err != nil {
		return err
	}
	return d.root.WriteJSON(d.file(r.VehicleID, r.ID, r.At), r)
}

// All returns every reading of a vehicle ordered by timestamp.
func (d *ReadingDir) All(vehicleID string) ([]ReadingRecord, error) {
	names, err := d.root.ListDir(filepath.Join("readings", "vehicle", vehicleID))
	if err != nil {
		return nil, err
	}
	records := make([]ReadingRecord, 0, len(names))
	for _, name := range names {
		var record ReadingRecord
		if err := d.root.ReadJSON(filepath.Join("readings", "vehicle", vehicleID, name), &record); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].At.Before(records[j].At) })
	return records, nil
}

// Last returns the newest reading of a vehicle.
func (d *ReadingDir) Last(vehicleID string) (ReadingRecord, bool, error) {
	records, err := d.All(vehicleID)
	if err != nil {
		return ReadingRecord{}, false, err
	}
	if len(records) == 0 {
		return ReadingRecord{}, false, nil
	}
	return records[len(records)-1], true, nil
}

// LastBefore returns the newest reading strictly before at.
func (d *ReadingDir) LastBefore(vehicleID string, at time.Time) (ReadingRecord, bool, error) {
	records, err := d.All(vehicleID)
	if err != nil {
		return ReadingRecord{}, false, err
	}
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].At.Before(at) {
			return records[i], true, nil
		}
	}
	return ReadingRecord{}, false, nil
}

// NextAfter returns the oldest reading strictly after at.
func (d *ReadingDir) NextAfter(vehicleID string, at time.Time) (ReadingRecord, bool, error) {
	records, err := d.All(vehicleID)
	if err != nil {
		return ReadingRecord{}, false, err
	}
	for _, record := range records {
		if record.At.After(at) {
			return record, true, nil
		}
	}
	return ReadingRecord{}, false, nil
}

// Count returns the number of persisted readings for a vehicle.
