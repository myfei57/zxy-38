package task

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"coldchain/internal/handover"
	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// ErrCheckpointRejected is returned when a checkpoint cannot be recorded.
var ErrCheckpointRejected = errors.New("task: checkpoint rejected")

// CheckpointRecord is one persisted check-in.
type CheckpointRecord struct {
	TaskID    string    `json:"task_id"`
	StopID    string    `json:"stop_id"`
	Planned   int       `json:"planned"`
	ArrivedAt time.Time `json:"arrived_at"`
}

// CheckpointService records check-ins against the planned route order.
type CheckpointService struct {
	root  *store.Root
	clock temp.Clock
	tasks *Service
}

// NewCheckpointService returns a CheckpointService bound to root.
func NewCheckpointService(root *store.Root, clock temp.Clock, tasks *Service) *CheckpointService {
	return &CheckpointService{root: root, clock: clock, tasks: tasks}
}

// CheckIn records a driver check-in. The planned-order gate lives in the
// handover package so the same order book is shared by route progress and the
// final handover.
func (c *CheckpointService) CheckIn(taskID, stopID string) (CheckpointRecord, error) {
	t, err := c.tasks.Get(taskID)
	if err != nil {
		return CheckpointRecord{}, err
	}
	if !t.Plan.Contains(stopID) {
		return CheckpointRecord{}, fmt.Errorf("%w: stop %q not in plan", ErrCheckpointRejected, stopID)
	}
	order := handover.NewStopOrder(c.root, taskID, t.Plan.StopIDs)
	if err := order.Advance(stopID, c.clock.Now()); err != nil {
		return CheckpointRecord{}, err
	}
	planned, _ := t.Plan.Position(stopID)
	record := CheckpointRecord{
		TaskID:    taskID,
		StopID:    stopID,
		Planned:   planned,
		ArrivedAt: c.clock.Now(),
	}
	name := fmt.Sprintf("%020d-%s.json", record.ArrivedAt.UnixNano(), stopID)
	if err := c.root.WriteJSON(filepath.Join("checkpoints", taskID, name), record); err != nil {
		return CheckpointRecord{}, err
	}
	return record, nil
}

// Records returns the recorded check-ins of a task in time order.
func (c *CheckpointService) Records(taskID string) ([]CheckpointRecord, error) {
	names, err := c.root.ListDir(filepath.Join("checkpoints", taskID))
	if err != nil {
		return nil, err
	}
	result := make([]CheckpointRecord, 0, len(names))
	for _, name := range names {
		var record CheckpointRecord
		if err := c.root.ReadJSON(filepath.Join("checkpoints", taskID, name), &record); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, nil
}

// Points converts the recorded check-ins into route points for temperature
// curve correlation.
func (c *CheckpointService) Points(taskID string) ([]temp.RoutePoint, error) {
	records, err := c.Records(taskID)
	if err != nil {
		return nil, err
	}
	points := make([]temp.RoutePoint, 0, len(records))
	for _, record := range records {
		points = append(points, temp.RoutePoint{
			StopID:  record.StopID,
			Planned: record.Planned,
			At:      record.ArrivedAt,
		})
	}
	return points, nil
}

// Covered returns the set of planned positions already checked in.
func (c *CheckpointService) Covered(taskID string) (map[int]bool, error) {
	records, err := c.Records(taskID)
	if err != nil {
		return nil, err
	}
	covered := make(map[int]bool, len(records))
	for _, record := range records {
		covered[record.Planned] = true
	}
	return covered, nil
}
