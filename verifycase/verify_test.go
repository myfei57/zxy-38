package verifycase

import (
	"testing"
	"time"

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

func TestCcEpochRolloverNoCrossAttribution(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	logs := store.NewLogStore(root, time.Hour)
	manager := temp.NewEpochManager(logs, clk)
	tailAt := base.Add(59*time.Minute + 59*time.Second)
	tail := store.LogEntry{
		ID:        "tail",
		VehicleID: "v1",
		Temp:      6,
		At:        tailAt,
		Epoch:     manager.Current(tailAt),
	}
	if err := logs.Write(tail); err != nil {
		t.Fatal(err)
	}
	next, err := manager.Rollover(base.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := logs.Read(next)
	if err != nil {
		t.Fatal(err)
	}
	attributed := manager.Attributed(next, entries)
	if len(attributed) != 0 {
		t.Fatalf("previous-epoch tail record attributed to new epoch: %+v", attributed)
	}
}
