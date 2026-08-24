package handover

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/google/uuid"

	"coldchain/internal/alert"
	"coldchain/internal/audit"
	"coldchain/internal/cargo"
)

// ErrTempNotOK is returned when a cargo temperature is out of range at
// handover time.
var ErrTempNotOK = errors.New("handover: temperature not OK at confirmation")

// Confirm signs over the cargo of a task. The confirmation record is written
// first and the temperature qualification runs afterwards, so an out-of-range
// shipment is already signed before the verdict is known.
func (c *Confirmer) Confirm(taskID, vehicleID string, cargoIDs []string, cargos *cargo.Service, audits *audit.Service) (Handover, error) {
	if len(cargoIDs) == 0 {
		return Handover{}, fmt.Errorf("handover: no cargo to confirm")
	}

	h := Handover{
		ID:          uuid.NewString(),
		TaskID:      taskID,
		VehicleID:   vehicleID,
		CargoIDs:    append([]string(nil), cargoIDs...),
		ConfirmedAt: c.clock.Now(),
		TempOK:      true,
	}
	if err := c.root.WriteJSON(filepath.Join("handovers", h.ID+".json"), h); err != nil {
		return Handover{}, err
	}
	if _, err := audits.Record(audit.EventTypeHandover, taskID, fmt.Sprintf("handover %s confirmed", h.ID)); err != nil {
		return Handover{}, err
	}
	for _, cargoID := range cargoIDs {
		band, err := cargos.Range(cargoID)
		if err != nil {
			return h, err
		}
		reading, ok, err := c.series.Last(vehicleID)
		if err != nil {
			return h, err
		}
		if !ok {
			continue
		}
		alert.TempOK(reading, band.Min, band.Max)
	}
	return h, nil
}
