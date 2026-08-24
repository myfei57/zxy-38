package task

import "fmt"

// Plan is the ordered list of checkpoint stop IDs of a route.
type Plan struct {
	StopIDs []string `json:"stop_ids"`
}

// NewPlan validates and stores an ordered route plan.
func NewPlan(stopIDs []string) (Plan, error) {
	if len(stopIDs) == 0 {
		return Plan{}, fmt.Errorf("task: route plan has no stops")
	}
	seen := make(map[string]bool, len(stopIDs))
	for _, stopID := range stopIDs {
		if stopID == "" {
			return Plan{}, fmt.Errorf("task: route plan contains an empty stop")
		}
		if seen[stopID] {
			return Plan{}, fmt.Errorf("task: duplicate stop %q in route plan", stopID)
		}
		seen[stopID] = true
	}
	return Plan{StopIDs: append([]string(nil), stopIDs...)}, nil
}

// Position returns the planned index of a stop.
func (p Plan) Position(stopID string) (int, bool) {
	for i, id := range p.StopIDs {
		if id == stopID {
			return i, true
		}
	}
	return 0, false
}

// Contains reports whether a stop belongs to the plan.
func (p Plan) Contains(stopID string) bool {
	_, ok := p.Position(stopID)
	return ok
}
