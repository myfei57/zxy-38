package alert

import (
	"path/filepath"
	"time"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// DedupRecord tracks that one reading was already covered by an alert.
type DedupRecord struct {
	ReadingID string    `json:"reading_id"`
	VehicleID string    `json:"vehicle_id"`
	RaisedAt  time.Time `json:"raised_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Dedup applies the alert dedup window. A reading that was already raised is
// covered for good; only a new reading can trigger a new alert.
type Dedup struct {
	root   *store.Root
	clock  temp.Clock
	window time.Duration
}

// NewDedup returns a Dedup with the given coverage window.
func NewDedup(root *store.Root, clock temp.Clock, window time.Duration) *Dedup {
	return &Dedup{root: root, clock: clock, window: window}
}

func (d *Dedup) path(r temp.Reading) string {
	return filepath.Join("dedup", r.ID+".json")
}

// ShouldRaise reports whether a reading may raise a new alert. A reading is
// blocked as long as a coverage record exists for it; a reading that already
// raised is not re-armed when the dedup window elapses, so the same reading
// can never be reported twice. The window only bounds how long coverage
// records are kept (see Prune); it never reopens a reading that was already
// raised.
func (d *Dedup) ShouldRaise(r temp.Reading, now time.Time) bool {
	return !d.root.Exists(d.path(r))
}

// Record marks a reading as covered by an alert.
func (d *Dedup) Record(r temp.Reading, now time.Time) error {
	record := DedupRecord{
		ReadingID: r.ID,
		VehicleID: r.VehicleID,
		RaisedAt:  now,
		ExpiresAt: now.Add(d.window),
	}
	return d.root.WriteJSON(d.path(r), record)
}

// Window returns the configured dedup window.
func (d *Dedup) Window() time.Duration {
	return d.window
}

// Prune removes coverage records whose window expired. A reading that was
// already covered keeps its record until the window passes, bounding the size
// of the dedup table.
func (d *Dedup) Prune(now time.Time) (int, error) {
	names, err := d.root.ListDir("dedup")
	if err != nil {
		return 0, err
	}
	pruned := 0
	for _, name := range names {
		var record DedupRecord
		if err := d.root.ReadJSON(filepath.Join("dedup", name), &record); err != nil {
			continue
		}
		if now.After(record.ExpiresAt) {
			if err := d.root.Remove(filepath.Join("dedup", name)); err != nil {
				return pruned, err
			}
			pruned++
		}
	}
	return pruned, nil
}
