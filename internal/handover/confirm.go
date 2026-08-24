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

// Confirm signs over the cargo of a task. The temperature of every cargo is
// qualified against its band first; only when every reading is in range is the
// confirmation recorded and signed. An out-of-range shipment is rejected before
// any handover or audit record is written.
func (c *Confirmer) Confirm(taskID, vehicleID string, cargoIDs []string, cargos *cargo.Service, audits *audit.Service) (Handover, error) {
	if len(cargoIDs) == 0 {
		return Handover{}, fmt.Errorf("handover: no cargo to confirm")
	}

	// Qualify the vehicle temperature against every cargo band before signing.
	// The confirmation must not be recorded until the verdict is known, so an
	// out-of-range shipment is rejected at the gate instead of after the fact.
	reading, ok, err := c.series.Last(vehicleID)
	if err != nil {
		return Handover{}, err
	}
	if !ok {
		return Handover{}, fmt.Errorf("%w: no reading for vehicle %s", ErrTempNotOK, vehicleID)
	}
	for _, cargoID := range cargoIDs {
		band, err := cargos.Range(cargoID)
		if err != nil {
			return Handover{}, err
		}
		if pass, reason := alert.TempOK(reading, band.Min, band.Max); !pass {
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
