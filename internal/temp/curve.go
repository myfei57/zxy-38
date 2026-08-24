package temp

import (
	"math"
	"time"
)

// Curve is the aggregated temperature curve of one vehicle trip.
type Curve struct {
	VehicleID string    `json:"vehicle_id"`
	Readings  []Reading `json:"readings"`
	Min       float64   `json:"min"`
	Max       float64   `json:"max"`
	Avg       float64   `json:"avg"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
}

// BuildCurve computes the min/max/average of a reading series.
func BuildCurve(vehicleID string, readings []Reading) Curve {
	curve := Curve{VehicleID: vehicleID, Readings: readings, Min: math.NaN(), Max: math.NaN()}
	if len(readings) == 0 {
		return curve
	}
	sum := 0.0
	curve.Start = readings[0].At
	curve.End = readings[len(readings)-1].At
	for i, reading := range readings {
		if i == 0 || reading.Temp < curve.Min {
			curve.Min = reading.Temp
		}
		if i == 0 || reading.Temp > curve.Max {
			curve.Max = reading.Temp
		}
		sum += reading.Temp
	}
	curve.Avg = sum / float64(len(readings))
	return curve
}

// ExceedsBand reports whether the curve crosses outside [min, max].
func (c Curve) ExceedsBand(min, max float64) bool {
	if math.IsNaN(c.Min) {
		return false
	}
	return c.Min < min || c.Max > max
}
