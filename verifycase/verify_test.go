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

func TestCcGapFillUsesPreviousReading(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 11, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	dir := store.NewReadingDir(root)
	if err := dir.Write(store.ReadingRecord{ID: "a", VehicleID: "v1", CargoID: "c1", Temp: 5, At: base}); err != nil {
		t.Fatal(err)
	}
	if err := dir.Write(store.ReadingRecord{ID: "b", VehicleID: "v1", CargoID: "c1", Temp: 15, At: base.Add(2 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	filler := temp.NewGapFiller(dir, clk)
	filled, err := filler.Fill("v1", base.Add(time.Minute), base.Add(2*time.Minute), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(filled) != 1 {
		t.Fatalf("expected one filled slot, got %d", len(filled))
	}
	if filled[0].Temp != 5 {
		t.Fatalf("gap filled with the next reading (%.2f) instead of the previous (5.00)", filled[0].Temp)
	}
}
