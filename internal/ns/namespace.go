package ns

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Namespace is a routing/area namespace that groups zones and route plans.
type Namespace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateNamespace registers a new namespace and persists it.
func (r *Registry) CreateNamespace(name string) (Namespace, error) {
	if name == "" {
		return Namespace{}, fmt.Errorf("ns: namespace name is empty")
	}
	ns := Namespace{
		ID:        uuid.NewString(),
		Name:      name,
		CreatedAt: r.clock.Now(),
	}
	if err := r.root.WriteJSON(filepath.Join("ns", "namespaces", ns.ID+".json"), ns); err != nil {
		return Namespace{}, err
	}
	return ns, nil
}

// Namespace returns one namespace by id.
func (r *Registry) Namespace(id string) (Namespace, error) {
	var ns Namespace
	if err := r.root.ReadJSON(filepath.Join("ns", "namespaces", id+".json"), &ns); err != nil {
		return Namespace{}, err
	}
	return ns, nil
}

// Namespaces lists every namespace.
func (r *Registry) Namespaces() ([]Namespace, error) {
	names, err := r.root.ListDir(filepath.Join("ns", "namespaces"))
	if err != nil {
		return nil, err
	}
	result := make([]Namespace, 0, len(names))
	for _, name := range names {
		var ns Namespace
		if err := r.root.ReadJSON(filepath.Join("ns", "namespaces", name), &ns); err != nil {
			return nil, err
		}
		result = append(result, ns)
	}
	return result, nil
}

// Rename updates the display name of an existing namespace.
func (r *Registry) Rename(id, name string) (Namespace, error) {
	ns, err := r.Namespace(id)
	if err != nil {
		return Namespace{}, err
	}
	if name == "" {
		return Namespace{}, fmt.Errorf("ns: new name is empty")
	}
	ns.Name = name
	if err := r.root.WriteJSON(filepath.Join("ns", "namespaces", ns.ID+".json"), ns); err != nil {
		return Namespace{}, err
	}
	return ns, nil
}
