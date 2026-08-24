package quota

import "time"

// DefaultDailyLimit is the platform-wide cap of temperature readings per
// vehicle per UTC day (one reading every 30 seconds).
const DefaultDailyLimit = 2880

// Remaining returns how many readings the vehicle may still take today.
func (s *Service) Remaining(vehicleID string, at time.Time) (int, error) {
	used, err := s.Used(vehicleID, at)
	if err != nil {
		return 0, err
	}
	remaining := s.limit - used
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

// ResetDay clears the counter of a previous day so retention can free space.
func (s *Service) ResetDay(vehicleID string, day time.Time) error {
	path := "quota/" + vehicleID + "/" + day.Format("20060102") + ".count"
	return s.root.Remove(path)
}
