package verifycase

import (
	"testing"
	"time"

	"coldchain/internal/cooler"
)

type manualClock struct {
	now      time.Time
	baseline time.Time
}

func (c *manualClock) Now() time.Time      { return c.now }
func (c *manualClock) Baseline() time.Time { return c.baseline }
func (c *manualClock) Set(t time.Time)     { c.now = t }
func (c *manualClock) Rebase(t time.Time)  { c.now = t; c.baseline = t }

func TestCcDutyCycleBoundaryAligned(t *testing.T) {
	base := time.Date(2026, 8, 24, 0, 7, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	controller := cooler.NewDutyController(clk, 10*time.Minute, 6*time.Minute)
	// The clock moves to 00:33. The live 10-minute cycle starts at 00:30, so
	// the compressor is 3 minutes into the run window and must keep running.
	clk.Set(base.Add(26 * time.Minute))
	if decision := controller.Decision(clk.Now()); decision != cooler.DutyRun {
		t.Fatalf("duty boundary misaligned: got %v, want run", decision)
	}
}
