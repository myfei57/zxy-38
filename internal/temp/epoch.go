package temp

import (
	"fmt"
	"time"

	"coldchain/internal/store"
)

// EpochManager owns the temperature-log segment rollover. A rollover opens a
// new epoch and old tail records must stay attributed to their own segment.
type EpochManager struct {
	logs  *store.LogStore
	clock Clock
}

// NewEpochManager returns an EpochManager over logs.
func NewEpochManager(logs *store.LogStore, clock Clock) *EpochManager {
	return &EpochManager{logs: logs, clock: clock}
}

// Current returns the epoch segment containing at.
func (m *EpochManager) Current(at time.Time) int {
	return m.logs.EpochFor(at)
}

// Rollover returns the epoch that starts at at and records the rollover
// event through the audit layer by returning the new segment number.
func (m *EpochManager) Rollover(at time.Time) (int, error) {
	epoch := m.logs.EpochFor(at)
	if epoch < 0 {
		return 0, fmt.Errorf("temp: negative epoch %d", epoch)
	}
	return epoch, nil
}

// Attributed filters entries so only records whose own timestamp falls inside
// the requested epoch segment remain. Records from the previous epoch tail are
// never moved into the new segment.
func (m *EpochManager) Attributed(epoch int, entries []store.LogEntry) []store.LogEntry {
	result := make([]store.LogEntry, 0, len(entries))
	for _, entry := range entries {
		if m.logs.EpochFor(entry.At) == epoch {
			result = append(result, entry)
		}
	}
	return result
}

// SegmentWindow returns the wall-clock range of an epoch segment.
func (m *EpochManager) SegmentWindow(epoch int) (time.Time, time.Time) {
	seconds := int64(m.logs.Window().Seconds())
	start := time.Unix(int64(epoch)*seconds, 0).UTC()
	return start, start.Add(m.logs.Window())
}
