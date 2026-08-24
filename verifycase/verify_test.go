package verifycase

import (
	"testing"
	"time"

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

func TestCcCorrelationCoversCheckpoints(t *testing.T) {
	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	readings := []temp.Reading{
		{ID: "a", VehicleID: "v1", Temp: 5, At: base},
		{ID: "b", VehicleID: "v1", Temp: 6, At: base.Add(10 * time.Minute)},
		{ID: "c", VehicleID: "v1", Temp: 7, At: base.Add(20 * time.Minute)},
		{ID: "d", VehicleID: "v1", Temp: 8, At: base.Add(30 * time.Minute)},
	}
	points := []temp.RoutePoint{
		{StopID: "S1", Planned: 0, At: base},
		{StopID: "S2", Planned: 1, At: base.Add(15 * time.Minute)},
		{StopID: "S3", Planned: 2, At: base.Add(25 * time.Minute)},
	}
	segments := temp.Correlate(readings, points)
	if len(segments) != len(points) {
		t.Fatalf("correlation skipped a checkpoint: got %d segments, want %d", len(segments), len(points))
	}
	covered := temp.CoveredPoints(segments)
	for _, want := range []int{0, 1, 2} {
		found := false
		for _, index := range covered {
			if index == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("checkpoint %d not covered by correlation: %v", want, covered)
		}
	}
}
