package audit

import (
	"fmt"
	"path/filepath"
)

// Record persists one audit event.
func (s *Service) Record(eventType EventType, entityID, detail string) (Event, error) {
	now := s.clock.Now()
	event := newEvent(eventType, entityID, detail, now)
	name := fmt.Sprintf("%020d-%s.json", now.UnixNano(), event.ID)
	if err := s.root.WriteJSON(filepath.Join("audit", name), event); err != nil {
		return Event{}, err
	}
	return event, nil
}
