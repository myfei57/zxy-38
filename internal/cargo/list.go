package cargo

import (
	"path/filepath"
	"sort"
)

// List returns the loading manifest of a vehicle ordered by load sequence.
// Handover receipts must follow this order so the ledger matches the actual
// loading sequence.
func (s *Service) List(vehicleID string) ([]Cargo, error) {
	names, err := s.root.ListDir(filepath.Join("cargo"))
	if err != nil {
		return nil, err
	}
	result := make([]Cargo, 0, len(names))
	for _, name := range names {
		var c Cargo
		if err := s.root.ReadJSON(filepath.Join("cargo", name), &c); err != nil {
			return nil, err
		}
		if c.VehicleID == vehicleID {
			result = append(result, c)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].LoadSeq < result[j].LoadSeq })
	return result, nil
}

// ByIDs returns the cargos whose IDs are in want, preserving manifest order.
func (s *Service) ByIDs(vehicleID string, want []string) ([]Cargo, error) {
	manifest, err := s.List(vehicleID)
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]bool, len(want))
	for _, id := range want {
		wanted[id] = true
	}
	result := make([]Cargo, 0, len(want))
	for _, item := range manifest {
		if wanted[item.ID] {
			result = append(result, item)
		}
	}
	return result, nil
}
