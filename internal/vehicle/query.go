package vehicle

// ByZone returns the vehicles assigned to a temperature zone.
func (s *Service) ByZone(zoneID string) ([]Vehicle, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	result := make([]Vehicle, 0, len(all))
	for _, v := range all {
		if v.ZoneID == zoneID {
			result = append(result, v)
		}
	}
	return result, nil
}

// EnabledCooler returns the first enabled cooler of a vehicle.
func (s *Service) EnabledCooler(vehicleID string) (Cooler, bool, error) {
	coolers, err := s.Coolers(vehicleID)
	if err != nil {
		return Cooler{}, false, err
	}
	for _, c := range coolers {
		if c.Enabled {
			return c, true, nil
		}
	}
	return Cooler{}, false, nil
}
