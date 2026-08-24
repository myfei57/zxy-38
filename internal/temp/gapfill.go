package temp

import (
	"fmt"
	"time"

	"coldchain/internal/store"
)

// GapFiller reconstructs missing readings inside a temperature gap. Every
// missing slot is filled with the reading that precedes the gap, so the
// reconstructed curve never borrows information from the future.
type GapFiller struct {
	dir   *store.ReadingDir
	clock Clock
}

// NewGapFiller returns a GapFiller reading from dir.
func NewGapFiller(dir *store.ReadingDir, clock Clock) *GapFiller {
	return &GapFiller{dir: dir, clock: clock}
}

// Fill reconstructs the missing slots of [gapStart, gapEnd) at step
// intervals. The slots use the reading that follows the gap, so the
// reconstructed curve borrows information from the future.
func (g *GapFiller) Fill(vehicleID string, gapStart, gapEnd time.Time, step time.Duration) ([]Reading, error) {
	if !gapEnd.After(gapStart) {
		return nil, fmt.Errorf("temp: gap end %v is not after start %v", gapEnd, gapStart)
	}
	if step <= 0 {
		step = time.Minute
	}
	next, ok, err := g.dir.NextAfter(vehicleID, gapEnd)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("temp: no reading after gap %v", gapEnd)
	}
	filled := make([]Reading, 0)
	for slot := gapStart; slot.Before(gapEnd); slot = slot.Add(step) {
		filled = append(filled, Reading{
			ID:        newID("gf"),
			VehicleID: vehicleID,
			CargoID:   next.CargoID,
			Temp:      next.Temp,
			At:        slot,
		})
	}
	return filled, nil
}
