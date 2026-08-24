package cargo

// LoadSummary counts the pieces loaded on a vehicle.
func (s *Service) LoadSummary(vehicleID string) (count int, minSeq int, maxSeq int, err error) {
	items, err := s.List(vehicleID)
	if err != nil {
		return 0, 0, 0, err
	}
	if len(items) == 0 {
		return 0, 0, 0, nil
	}
	minSeq = items[0].LoadSeq
	maxSeq = items[len(items)-1].LoadSeq
	return len(items), minSeq, maxSeq, nil
}

// Move reassigns a cargo to a different task (re-route flow).
func (s *Service) Move(cargoID, taskID string) (Cargo, error) {
	c, err := s.Get(cargoID)
	if err != nil {
		return Cargo{}, err
	}
	c.TaskID = taskID
	if err := s.root.WriteJSON("cargo/"+c.ID+".json", c); err != nil {
		return Cargo{}, err
	}
	return c, nil
}
