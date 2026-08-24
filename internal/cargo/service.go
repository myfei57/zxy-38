package cargo

import (
	"coldchain/internal/ns"
	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// Service is the cargo registry.
type Service struct {
	root       *store.Root
	clock      temp.Clock
	namespaces *ns.Registry
}

// NewService returns the cargo registry bound to root.
func NewService(root *store.Root, clock temp.Clock, namespaces *ns.Registry) *Service {
	return &Service{root: root, clock: clock, namespaces: namespaces}
}
