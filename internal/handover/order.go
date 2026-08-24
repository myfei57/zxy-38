package handover

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"coldchain/internal/store"
)

// ErrOutOfOrder is returned when a checkpoint arrives out of planned order.
var ErrOutOfOrder = errors.New("handover: checkpoint out of planned order")

// stopOrderState is the persisted progress of one route order book.
type stopOrderState struct {
	Plan    []string      `json:"plan"`
	Visited []visitedStop `json:"visited"`
	Next    int           `json:"next"`
}

// visitedStop is one checked-in stop with its arrival time.
type visitedStop struct {
	StopID string    `json:"stop_id"`
	At     time.Time `json:"at"`
}

// StopOrder is the shared planned-order book of a route. Checkpoints may only
// advance in the order of the plan; the final handover reuses the same book to
// decide whether every stop was actually visited.
type StopOrder struct {
	root   *store.Root
	taskID string
	state  stopOrderState
}

// NewStopOrder loads (or creates) the order book of a task.
func NewStopOrder(root *store.Root, taskID string, plan []string) *StopOrder {
	order := &StopOrder{root: root, taskID: taskID}
	order.state = stopOrderState{Plan: append([]string(nil), plan...)}
	var persisted stopOrderState
	if err := root.ReadJSON(filepath.Join("order", taskID+".json"), &persisted); err == nil {
		order.state = persisted
	}
	return order
}

// Expected returns the next planned stop that must check in.
func (o *StopOrder) Expected() string {
	if o.state.Next >= len(o.state.Plan) {
		return ""
	}
	return o.state.Plan[o.state.Next]
}

// Advance records a check-in only when the stop is the next one planned. A
// stop that belongs to the plan but is not next is rejected, so a skipped
// stop stays unvisited: it remains the expected stop, it never appears in the
// visited list, and the route cannot be reported complete until it is reached
// in order.
func (o *StopOrder) Advance(stopID string, at time.Time) error {
	if !o.contains(stopID) {
		return fmt.Errorf("%w: stop %q not in plan", ErrOutOfOrder, stopID)
	}
	expected := o.Expected()
	if expected == "" {
		return fmt.Errorf("%w: stop %q not expected (route complete)", ErrOutOfOrder, stopID)
	}
	if expected != stopID {
		return fmt.Errorf("%w: stop %q not next (expected %q)", ErrOutOfOrder, stopID, expected)
	}
	o.state.Visited = append(o.state.Visited, visitedStop{StopID: stopID, At: at})
	o.state.Next++
	return o.persist()
}

func (o *StopOrder) contains(stopID string) bool {
	for _, id := range o.state.Plan {
		if id == stopID {
			return true
		}
	}
	return false
}

// Complete reports whether the whole planned route was consumed in order.
func (o *StopOrder) Complete() bool {
	return o.state.Next == len(o.state.Plan)
}

// Visited returns the stops checked in so far.
func (o *StopOrder) Visited() []string {
	ids := make([]string, 0, len(o.state.Visited))
	for _, visit := range o.state.Visited {
		ids = append(ids, visit.StopID)
	}
	return ids
}

// Position returns the planned index of a visited stop.
func (o *StopOrder) Position(stopID string) int {
	for i, id := range o.state.Plan {
		if id == stopID {
			return i
		}
	}
	return -1
}

func (o *StopOrder) persist() error {
	return o.root.WriteJSON(filepath.Join("order", o.taskID+".json"), o.state)
}

// Reset clears the order book (used when a route is replanned).
func (o *StopOrder) Reset() error {
	o.state = stopOrderState{Plan: append([]string(nil), o.state.Plan...)}
	return o.persist()
}
