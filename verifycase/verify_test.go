package verifycase

import (
	"testing"
	"time"

	"coldchain/internal/store"
	"coldchain/internal/task"
)

type manualClock struct {
	now      time.Time
	baseline time.Time
}

func (c *manualClock) Now() time.Time      { return c.now }
func (c *manualClock) Baseline() time.Time { return c.baseline }
func (c *manualClock) Set(t time.Time)     { c.now = t }
func (c *manualClock) Rebase(t time.Time)  { c.now = t; c.baseline = t }

func TestCcCheckpointFollowsPlanOrder(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 6, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	tasks := task.NewService(root, clk)
	created, err := tasks.Create("v1", []string{"A", "B", "C"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkpoints := task.NewCheckpointService(root, clk, tasks)
	if _, err := checkpoints.CheckIn(created.ID, "A"); err != nil {
		t.Fatalf("first planned checkpoint rejected: %v", err)
	}
	// C is the third stop; B is still expected. Arriving at C out of order
	// must be rejected so the skipped stop cannot hide behind arrival order.
	if _, err := checkpoints.CheckIn(created.ID, "C"); err == nil {
		t.Fatalf("out-of-order checkpoint C accepted while %q was expected", "B")
	}
}
