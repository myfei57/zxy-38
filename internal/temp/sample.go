package temp

import (
	"fmt"

	"coldchain/internal/quota"
)

// Sampler performs the periodic sampling step: quota gate, reading append and
// quota consume. The alert evaluation happens in the console layer after a
// successful sample.
type Sampler struct {
	series *Series
	quota  *quota.Service
	clock  Clock
}

// NewSampler returns a Sampler wiring series, quota and clock.
func NewSampler(series *Series, quotaService *quota.Service, clock Clock) *Sampler {
	return &Sampler{series: series, quota: quotaService, clock: clock}
}

// Sample gates, appends and counts one temperature reading.
func (s *Sampler) Sample(vehicleID, cargoID string, value float64) (Reading, error) {
	now := s.clock.Now()
	used, err := s.quota.Used(vehicleID, now)
	if err != nil {
		return Reading{}, err
	}
	if used >= s.quota.Limit() {
		return Reading{}, quota.ErrExceeded
	}
	reading := Reading{
		VehicleID: vehicleID,
		CargoID:   cargoID,
		Temp:      value,
		At:        now,
	}
	persisted, err := s.series.Append(reading)
	if err != nil {
		return Reading{}, err
	}
	if _, err := s.quota.Consume(vehicleID, now); err != nil {
		return Reading{}, fmt.Errorf("temp: quota consume after append: %w", err)
	}
	return persisted, nil
}
