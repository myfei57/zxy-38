package temp

import (
	"fmt"

	"github.com/google/uuid"
)

// newID generates a namespaced identifier for readings and gap fills.
func newID(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, uuid.NewString())
}
