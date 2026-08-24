package verifycase

import (
	"reflect"
	"testing"
	"time"

	"coldchain/internal/cargo"
	"coldchain/internal/handover"
	"coldchain/internal/ns"
	"coldchain/internal/store"
)

type manualClock struct {
	now      time.Time
	baseline time.Time
}

func (c *manualClock) Now() time.Time      { return c.now }
func (c *manualClock) Baseline() time.Time { return c.baseline }
func (c *manualClock) Set(t time.Time)     { c.now = t }
func (c *manualClock) Rebase(t time.Time)  { c.now = t; c.baseline = t }

func TestCcReceiptFollowsCargoOrder(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	base := time.Date(2026, 8, 24, 8, 30, 0, 0, time.UTC)
	clk := &manualClock{now: base, baseline: base}
	namespaces := ns.NewRegistry(root, clk)
	space, err := namespaces.CreateNamespace("east")
	if err != nil {
		t.Fatal(err)
	}
	zone, err := namespaces.AddZone(space.ID, "fresh", 0, 12)
	if err != nil {
		t.Fatal(err)
	}
	cargos := cargo.NewService(root, clk, namespaces)
	c1, err := cargos.Load("生鲜1", "v1", "t1", zone.ID, cargo.TempRange{Min: 0, Max: 10})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := cargos.Load("生鲜2", "v1", "t1", zone.ID, cargo.TempRange{Min: 0, Max: 10})
	if err != nil {
		t.Fatal(err)
	}
	c3, err := cargos.Load("生鲜3", "v1", "t1", zone.ID, cargo.TempRange{Min: 0, Max: 10})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := cargos.List("v1")
	if err != nil {
		t.Fatal(err)
	}
	// The batch arrives at the gate in a different order than the loading
	// manifest; receipts must still follow the manifest order.
	arrival := []string{c2.ID, c1.ID, c3.ID}
	receipts := handover.BatchReceipts(manifest, arrival, "h1", "t1", clk.Now())
	got := make([]string, 0, len(receipts))
	for _, receipt := range receipts {
		got = append(got, receipt.CargoID)
	}
	want := []string{c1.ID, c2.ID, c3.ID}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("receipts do not follow cargo list order: got %v want %v", got, want)
	}
}
