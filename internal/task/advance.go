package task

import (
	"errors"
	"fmt"

	"coldchain/internal/audit"
)

// ErrInvalidTransition is returned when a task state migration is illegal.
var ErrInvalidTransition = errors.New("task: invalid state transition")

var taskTransitions = map[State]map[State]bool{
	StateLoading:    {StateRunning: true},
	StateRunning:    {StateArrived: true},
	StateArrived:    {StateHandedOver: true},
	StateHandedOver: {},
}

func validateTaskTransition(from, to State) error {
	if from == to {
		return fmt.Errorf("%w: %q is already current", ErrInvalidTransition, from)
	}
	next, ok := taskTransitions[from]
	if !ok || !next[to] {
		return fmt.Errorf("%w: %q -> %q", ErrInvalidTransition, from, to)
	}
	return nil
}

// Start moves a task from loading to running.
func (s *Service) Start(id string) (Task, error) {
	return s.transition(id, StateRunning, "task started")
}

// Arrive moves a task from running to arrived.
func (s *Service) Arrive(id string) (Task, error) {
	return s.transition(id, StateArrived, "task arrived")
}

// HandedOver moves a task from arrived to handed-over.
func (s *Service) HandedOver(id string) (Task, error) {
	return s.transition(id, StateHandedOver, "task handed over")
}

func (s *Service) transition(id string, to State, detail string) (Task, error) {
	t, err := s.Get(id)
	if err != nil {
		return Task{}, err
	}
	if err := validateTaskTransition(t.State, to); err != nil {
		return Task{}, err
	}
	t.State = to
	if err := s.Save(t); err != nil {
		return Task{}, err
	}
	audits := audit.NewService(s.root, s.clock)
	if _, err := audits.Record(audit.EventTypeTask, id, detail); err != nil {
		return Task{}, err
	}
	return t, nil
}
