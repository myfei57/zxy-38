package handover

import (
	"path/filepath"
	"sort"
	"time"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// Handover is one signed-over shipment group.
type Handover struct {
	ID          string    `json:"id"`
	TaskID      string    `json:"task_id"`
	VehicleID   string    `json:"vehicle_id"`
	CargoIDs    []string  `json:"cargo_ids"`
	ConfirmedAt time.Time `json:"confirmed_at"`
	TempOK      bool      `json:"temp_ok"`
}

// Receipt is one cargo line of a batch handover. Receipts follow the loading
// manifest order so the ledger matches the actual load sequence.
type Receipt struct {
	ID         string    `json:"id"`
	HandoverID string    `json:"handover_id"`
	CargoID    string    `json:"cargo_id"`
	TaskID     string    `json:"task_id"`
	SignedAt   time.Time `json:"signed_at"`
	Seq        int       `json:"seq"`
}

// Confirmer performs the handover qualification and persistence.
type Confirmer struct {
	root   *store.Root
	clock  temp.Clock
	series *temp.Series
}

// NewConfirmer returns a Confirmer bound to root.
func NewConfirmer(root *store.Root, clock temp.Clock, series *temp.Series) *Confirmer {
	return &Confirmer{root: root, clock: clock, series: series}
}

// Records returns the handovers of a task in time order.
func (c *Confirmer) Records(taskID string) ([]Handover, error) {
	names, err := c.root.ListDir(filepath.Join("handovers"))
	if err != nil {
		return nil, err
	}
	result := make([]Handover, 0, len(names))
	for _, name := range names {
		var h Handover
		if err := c.root.ReadJSON(filepath.Join("handovers", name), &h); err != nil {
			return nil, err
		}
		if h.TaskID == taskID {
			result = append(result, h)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ConfirmedAt.Before(result[j].ConfirmedAt) })
	return result, nil
}

// All returns every persisted handover.
func (c *Confirmer) All() ([]Handover, error) {
	names, err := c.root.ListDir(filepath.Join("handovers"))
	if err != nil {
		return nil, err
	}
	result := make([]Handover, 0, len(names))
	for _, name := range names {
		var h Handover
		if err := c.root.ReadJSON(filepath.Join("handovers", name), &h); err != nil {
			return nil, err
		}
		result = append(result, h)
	}
	return result, nil
}
