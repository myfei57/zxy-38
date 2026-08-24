package verifycase

import (
	"testing"
	"time"

	"coldchain/internal/alert"
	"coldchain/internal/audit"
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

func TestCcDedupCoversOldReading(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	audits := audit.NewService(root, clk)
	service := alert.NewService(root, clk, 30*time.Minute, audits)
	policy := temp.VerdictPolicy{Min: 2, Max: 8}
	reading := temp.Reading{
		ID:        "r-1",
		VehicleID: "v1",
		CargoID:   "c1",
		Temp:      12,
		At:        base,
	}
	if _, raised, err := service.Evaluate(reading, policy, false, base); err != nil {
		t.Fatal(err)
	} else if !raised {
		t.Fatal("expected the first over-temperature alert")
	}
	// The same reading is evaluated again after the dedup window expired; it
	// was already covered and must not raise a second alert.
	clk.Set(base.Add(40 * time.Minute))
	if _, raised, err := service.Evaluate(reading, policy, false, clk.Now()); err != nil {
		t.Fatal(err)
	} else if raised {
		t.Fatalf("the same reading re-triggered after the dedup window expired")
	}
}
