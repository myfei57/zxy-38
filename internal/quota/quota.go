package quota

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"coldchain/internal/store"
)

// ErrExceeded is returned when a vehicle already used its daily sampling
// quota.
var ErrExceeded = errors.New("quota: daily sampling quota exceeded")

// Service counts temperature readings per vehicle per UTC day.
type Service struct {
	root  *store.Root
	limit int
}

// NewService returns a quota service allowing limit readings per day.
func NewService(root *store.Root, limit int) *Service {
	if limit <= 0 {
		limit = 2880
	}
	return &Service{root: root, limit: limit}
}

// Limit returns the per-day cap.
func (s *Service) Limit() int {
	return s.limit
}

// DayWindow returns the UTC day start containing at.
func (s *Service) DayWindow(at time.Time) time.Time {
	y, m, d := at.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) counterFile(vehicleID string, at time.Time) string {
	day := s.DayWindow(at).Format("20060102")
	return filepath.Join("quota", vehicleID, day+".count")
}

// Used returns how many readings were consumed on the day containing at.
func (s *Service) Used(vehicleID string, at time.Time) (int, error) {
	data, err := s.root.ReadFile(s.counterFile(vehicleID, at))
	if err != nil {
		if store.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	count, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, fmt.Errorf("quota: corrupt counter: %w", err)
	}
	return count, nil
}

// Consume increments the day counter by one and returns the new count.
func (s *Service) Consume(vehicleID string, at time.Time) (int, error) {
	used, err := s.Used(vehicleID, at)
	if err != nil {
		return 0, err
	}
	if used >= s.limit {
		return used, ErrExceeded
	}
	next := used + 1
	if err := s.root.WriteFile(s.counterFile(vehicleID, at), []byte(strconv.Itoa(next))); err != nil {
		return 0, err
	}
	return next, nil
}
