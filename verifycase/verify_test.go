package verifycase

import (
	"testing"
	"time"

	"coldchain/internal/audit"
	"coldchain/internal/cargo"
	"coldchain/internal/handover"
	"coldchain/internal/ns"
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

func TestCcHandoverAfterTempOk(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 7, 0, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	audits := audit.NewService(root, clk)
	namespaces := ns.NewRegistry(root, clk)
	space, err := namespaces.CreateNamespace("north")
	if err != nil {
		t.Fatal(err)
	}
	zone, err := namespaces.AddZone(space.ID, "vaccine", 2, 8)
	if err != nil {
		t.Fatal(err)
	}
	cargos := cargo.NewService(root, clk, namespaces)
	item, err := cargos.Load("疫苗A", "v1", "t1", zone.ID, cargo.TempRange{Min: 2, Max: 8})
	if err != nil {
		t.Fatal(err)
	}
	series := temp.NewSeries(root, clk)
	if _, err := series.Append(temp.Reading{
		ID:        "r1",
		VehicleID: "v1",
		CargoID:   item.ID,
		Temp:      12,
		At:        base,
	}); err != nil {
		t.Fatal(err)
	}
	confirmer := handover.NewConfirmer(root, clk, series)
	// The box temperature (12°C) is out of the vaccine band [2, 8]°C; the
	// handover must be rejected before any confirmation record is written.
	if _, err := confirmer.Confirm("t1", "v1", []string{item.ID}, cargos, audits); err == nil {
		t.Fatalf("handover confirmed while cargo temperature was out of range")
	}
	records, err := confirmer.Records("t1")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("out-of-range handover left %d confirmation records", len(records))
	}
}
