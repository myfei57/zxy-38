package store

import (
	"fmt"
	"path/filepath"
	"sort"
	"time"
)

// LogEntry is one persisted temperature-log line inside an epoch segment.
type LogEntry struct {
	ID        string    `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	Temp      float64   `json:"temp"`
	At        time.Time `json:"at"`
	Epoch     int       `json:"epoch"`
}

// LogStore persists temperature log entries grouped by integer epoch
// segments. Each epoch owns a directory so rollover statistics can read a
// single segment without scanning unrelated records.
type LogStore struct {
	root   *Root
	window time.Duration
}

// NewLogStore returns a LogStore with the given epoch window.
func NewLogStore(root *Root, window time.Duration) *LogStore {
	return &LogStore{root: root, window: window}
}

// Window returns the configured epoch window.
func (s *LogStore) Window() time.Duration {
	return s.window
}

// EpochFor maps a timestamp to its epoch segment. The boundary is the epoch
// window aligned to the Unix zero point, so the whole segment is covered by
// [EpochFor*Window, (EpochFor+1)*Window).
func (s *LogStore) EpochFor(at time.Time) int {
	if s.window <= 0 {
		return int(at.Unix() / 3600)
	}
	seconds := int64(s.window.Seconds())
	return int((at.Unix() + seconds - 1) / seconds)
}

func (s *LogStore) dir(epoch int) string {
	return filepath.Join("log", fmt.Sprintf("epoch-%06d", epoch))
}

// Write persists one log entry into its epoch directory.
func (s *LogStore) Write(entry LogEntry) error {
	if entry.ID == "" {
		return fmt.Errorf("store: log entry id is empty")
	}
	name := fmt.Sprintf("%020d-%s.json", entry.At.UnixNano(), entry.ID)
	return s.root.WriteJSON(filepath.Join(s.dir(entry.Epoch), name), entry)
}

// Read returns every entry persisted under an epoch, ordered by time.
func (s *LogStore) Read(epoch int) ([]LogEntry, error) {
	names, err := s.root.ListDir(s.dir(epoch))
	if err != nil {
		return nil, err
	}
	entries := make([]LogEntry, 0, len(names))
	for _, name := range names {
		var entry LogEntry
		if err := s.root.ReadJSON(filepath.Join(s.dir(epoch), name), &entry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	return entries, nil
}

// Epochs returns all epoch numbers that have at least one persisted entry.
func (s *LogStore) Epochs() ([]int, error) {
	names, err := s.root.ListDir("log")
	if err != nil {
		return nil, err
	}
	epochs := make([]int, 0, len(names))
	for _, name := range names {
		var epoch int
		if _, err := fmt.Sscanf(name, "epoch-%d", &epoch); err == nil {
			epochs = append(epochs, epoch)
		}
	}
	sort.Ints(epochs)
	return epochs, nil
}

// RemoveEpoch deletes one epoch segment (used by retention).
func (s *LogStore) RemoveEpoch(epoch int) error {
	dir := s.dir(epoch)
	names, err := s.root.ListDir(dir)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := s.root.Remove(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}
