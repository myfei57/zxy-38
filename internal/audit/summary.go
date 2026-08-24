package audit

// Summary counts audit events by type.
func (s *Service) Summary() (map[EventType]int, error) {
	events, err := s.List("")
	if err != nil {
		return nil, err
	}
	summary := make(map[EventType]int)
	for _, event := range events {
		summary[event.Type]++
	}
	return summary, nil
}

// Count returns how many events of a type exist for an entity.
func (s *Service) Count(eventType EventType, entityID string) (int, error) {
	events, err := s.List(entityID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, event := range events {
		if event.Type == eventType {
			count++
		}
	}
	return count, nil
}
