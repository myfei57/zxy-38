package verifycase

import (
	"testing"
	"time"

	"coldchain/internal/cooler"
	"coldchain/internal/store"
	"coldchain/internal/temp"
)

type manualClock struct {
	now      time.Time
	baseline time.Time
}

func (c *manualClock) Now() time.Time      { return c.now }
func (c *manualClock) Baseline() time.Time { return c.baseline }
func (c *manualClock) Set(t time.Time)     { c.now = t }
func (c *manualClock) Rebase(t time.Time)  { c.now = t; c.baseline = t }

func TestCcColdStartVerdictSeparate(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	tracker := cooler.NewRestartTracker(root, clk, 5*time.Minute)
	if err := tracker.Restart("v1", base); err != nil {
		t.Fatal(err)
	}
	clk.Set(base.Add(time.Minute))
	if !tracker.ColdStart("v1", clk.Now()) {
		t.Fatal("expected the box to be in the cold-start phase")
	}
	policy := temp.VerdictPolicy{Min: 2, Max: 8, WarmupTolerance: 2}
	reading := temp.Reading{ID: "r1", VehicleID: "v1", CargoID: "c1", Temp: 9, At: clk.Now()}
	// 9°C is 1°C above the band but inside the warm-up tolerance; the box is
	// still re-cooling after the restart, so this must not be a false alarm.
	if verdict := policy.Evaluate(reading, tracker.ColdStart("v1", clk.Now())); verdict == temp.VerdictOver {
		t.Fatalf("cold-start reading treated as steady-state over-temperature")
	}
}
