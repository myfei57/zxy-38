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

// Confirm signs over the cargo of a task. The temperature qualification must
// pass before the handover record is written; an out-of-range shipment is
// rejected and leaves no record behind.
func (c *Confirmer) Confirm(taskID, vehicleID string, cargoIDs []string, cargos *cargo.Service, audits *audit.Service) (Handover, error) {
	if len(cargoIDs) == 0 {
		return Handover{}, fmt.Errorf("handover: no cargo to confirm")
	}
	for _, cargoID := range cargoIDs {
		band, err := cargos.Range(cargoID)
		if err != nil {
			return Handover{}, err
		}
		reading, ok, err := c.series.Last(vehicleID)
		if err != nil {
			return Handover{}, err
		}
		if !ok {
			return Handover{}, fmt.Errorf("%w: no temperature reading for %s", ErrTempNotOK, cargoID)
		}
		okTemp, reason := alert.TempOK(reading, band.Min, band.Max)
		if !okTemp {
			return Handover{}, fmt.Errorf("%w: %s", ErrTempNotOK, reason)
		}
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
	return h, nil
}
