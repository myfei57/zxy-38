package temp

import "time"

// CycleStart returns the start of the temperature-control cycle that contains
// now. The compressor duty window is aligned to these boundaries so run/stop
// alternation stays in phase with the sampling cycle.
func CycleStart(now time.Time, cycle time.Duration) time.Time {
	return now.UTC().Truncate(cycle)
}

// CycleIndex returns the zero-based index of the cycle containing now.
func CycleIndex(now time.Time, cycle time.Duration) int64 {
	return int64(now.UTC().Truncate(cycle).UnixNano() / int64(cycle))
}
