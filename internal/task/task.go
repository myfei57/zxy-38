package task

import (
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// State is the transport task lifecycle state.
type State string

const (
	// StateLoading means cargo is being loaded.
	StateLoading State = "loading"
	// StateRunning means the vehicle is on the road.
	StateRunning State = "running"
	// StateArrived means the vehicle reached the destination yard.
	StateArrived State = "arrived"
	// StateHandedOver means the cargo was signed over.
	StateHandedOver State = "handed-over"
)

// Task is one transport mission with a planned route.
type Task struct {
	ID        string    `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	CargoIDs  []string  `json:"cargo_ids"`
	State     State     `json:"state"`
	Plan      Plan      `json:"plan"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Service manages transport tasks.
type Service struct {
	root  *store.Root
	clock temp.Clock
}

// NewService returns the task service bound to root.
func NewService(root *store.Root, clock temp.Clock) *Service {
	return &Service{root: root, clock: clock}
}

// Create registers a task for a vehicle with a planned route and cargo list.
func (s *Service) Create(vehicleID string, stopIDs, cargoIDs []string) (Task, error) {
	plan, err := NewPlan(stopIDs)
	if err != nil {
		return Task{}, err
	}
	t := Task{
		ID:        uuid.NewString(),
		VehicleID: vehicleID,
		CargoIDs:  append([]string(nil), cargoIDs...),
		State:     StateLoading,
		Plan:      plan,
		CreatedAt: s.clock.Now(),
		UpdatedAt: s.clock.Now(),
	}
	if err := s.root.WriteJSON(filepath.Join("tasks", t.ID+".json"), t); err != nil {
		return Task{}, err
	}
	return t, nil
}

// Get returns one task by id.
func (s *Service) Get(id string) (Task, error) {
	var t Task
	if err := s.root.ReadJSON(filepath.Join("tasks", id+".json"), &t); err != nil {
		return Task{}, err
	}
	return t, nil
}

// List returns every task.
func (s *Service) List() ([]Task, error) {
	names, err := s.root.ListDir(filepath.Join("tasks"))
	if err != nil {
		return nil, err
	}
	result := make([]Task, 0, len(names))
	for _, name := range names {
		var t Task
		if err := s.root.ReadJSON(filepath.Join("tasks", name), &t); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, nil
}

// Save persists a task after a transition.
func (s *Service) Save(t Task) error {
	t.UpdatedAt = s.clock.Now()
	return s.root.WriteJSON(filepath.Join("tasks", t.ID+".json"), t)
}

// UnloadedTasks returns the loading-stage tasks of a vehicle.
func (s *Service) UnloadedTasks(vehicleID string) ([]Task, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	result := make([]Task, 0, len(all))
	for _, t := range all {
		if t.VehicleID == vehicleID && t.State == StateLoading {
			result = append(result, t)
		}
	}
	return result, nil
}
