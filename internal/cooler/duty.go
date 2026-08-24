package cooler

import (
	"time"

	"coldchain/internal/temp"
)

// DutyDecision is the compressor duty-cycle verdict.
type DutyDecision int

const (
	// DutyRun means the compressor must run.
	DutyRun DutyDecision = iota
	// DutyStop means the compressor must stop.
	DutyStop
)

// DutyController alternates compressor run/stop inside each temperature
// control cycle. The window boundary follows the live cycle grid so the
// alternation never drifts out of phase with sampling.
type DutyController struct {
	clock     temp.Clock
	cycle     time.Duration
	runWindow time.Duration
	anchor    time.Time
}

// NewDutyController returns a controller with the given cycle and run window.
func NewDutyController(clock temp.Clock, cycle, runWindow time.Duration) *DutyController {
	return &DutyController{
		clock:     clock,
		cycle:     cycle,
		runWindow: runWindow,
		anchor:    temp.CycleStart(clock.Now(), cycle),
	}
}

// Decision evaluates the duty state at now, aligned to the live cycle start.
func (d *DutyController) Decision(now time.Time) DutyDecision {
	if now.IsZero() {
		now = d.clock.Now()
	}
	start := d.anchor
	if now.Sub(start) < d.runWindow {
		return DutyRun
	}
	return DutyStop
}

// Cycle returns the configured control cycle.
func (d *DutyController) Cycle() time.Duration {
	return d.cycle
}
