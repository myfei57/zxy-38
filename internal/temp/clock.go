package temp

import "time"

// Clock is the platform time source. Baseline is the reference epoch the
// platform clock service is calibrated against; schedulers anchor their
// windows to the live baseline so recalibration takes effect immediately.
type Clock interface {
	Now() time.Time
	Baseline() time.Time
}

// SystemClock reads the real wall clock and anchors its baseline to process
// start.
type SystemClock struct {
	baseline time.Time
}

// NewSystemClock returns a Clock bound to the real wall clock.
func NewSystemClock() Clock {
	return SystemClock{baseline: time.Now()}
}

// Now returns the current wall-clock time.
func (c SystemClock) Now() time.Time {
	return time.Now()
}

// Baseline returns the process-start calibration epoch.
func (c SystemClock) Baseline() time.Time {
	return c.baseline
}
