package ns

import (
	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// Registry manages namespaces and temperature zones on top of the file store.
type Registry struct {
	root  *store.Root
	clock temp.Clock
}

// NewRegistry returns a Registry persisting under root.
func NewRegistry(root *store.Root, clock temp.Clock) *Registry {
	return &Registry{root: root, clock: clock}
}
