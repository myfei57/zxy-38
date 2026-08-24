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

func TestCcDefrostWindowAlignedToClock(t *testing.T) {
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	planner := cooler.NewDefrostPlanner(clk, cooler.DefrostPolicy{
		Duration: 30 * time.Minute,
		Period:   2 * time.Hour,
	})
	// Ops recalibrate the master clock forward by 45 minutes. The defrost
	// windows must realign to the corrected baseline.
	clk.Rebase(base.Add(45 * time.Minute))
	// At 2h20m past the original base the vehicle is in the delivery peak.
	// Under the recalibrated baseline the next defrost slot starts at 2h45m,
	// so no defrost may run at this moment.
	now := base.Add(2*time.Hour + 20*time.Minute)
	if decision := planner.Evaluate(now); decision != cooler.DecisionIdle {
		t.Fatalf("defrost ran during delivery peak after clock recalibration: %v", decision)
	}
}
