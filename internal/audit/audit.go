package audit

import (
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// EventType classifies audit events.
type EventType string

const (
	// EventTypeSample records a temperature sample.
	EventTypeSample EventType = "sample"
	// EventTypeTask records task transitions.
	EventTypeTask EventType = "task"
	// EventTypeHandover records handover confirmations.
	EventTypeHandover EventType = "handover"
	// EventTypeAlert records alert raises and retries.
	EventTypeAlert EventType = "alert"
	// EventTypeCooler records cooler state changes.
	EventTypeCooler EventType = "cooler"
	// EventTypeQuota records quota enforcement.
	EventTypeQuota EventType = "quota"
)

// Event is one immutable audit entry.
type Event struct {
	ID       string    `json:"id"`
	Type     EventType `json:"type"`
	EntityID string    `json:"entity_id"`
	Detail   string    `json:"detail"`
	At       time.Time `json:"at"`
}

// Service persists audit events.
type Service struct {
	root  *store.Root
	clock temp.Clock
}

// NewService returns an audit service bound to root.
func NewService(root *store.Root, clock temp.Clock) *Service {
	return &Service{root: root, clock: clock}
}

// List returns the events of an entity in time order.
func (s *Service) List(entityID string) ([]Event, error) {
	names, err := s.root.ListDir(filepath.Join("audit"))
	if err != nil {
		return nil, err
	}
	result := make([]Event, 0, len(names))
	for _, name := range names {
		var event Event
		if err := s.root.ReadJSON(filepath.Join("audit", name), &event); err != nil {
			return nil, err
		}
		if entityID == "" || event.EntityID == entityID {
			result = append(result, event)
		}
	}
	return result, nil
}

// newEvent builds an event with a generated ID.
func newEvent(eventType EventType, entityID, detail string, at time.Time) Event {
	return Event{
		ID:       uuid.NewString(),
		Type:     eventType,
		EntityID: entityID,
		Detail:   detail,
		At:       at,
	}
}
