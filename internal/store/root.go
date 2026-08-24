package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrNotFound is returned when a persisted record does not exist.
var ErrNotFound = errors.New("store: record not found")

// Root owns the data directory of the cold-chain platform. Every component
// writes through Root so paths stay inside the data tree and file writes are
// atomic.
type Root struct {
	base string
}

// NewRoot returns a Root bound to base. The directory is created lazily on the
// first write.
func NewRoot(base string) *Root {
	return &Root{base: filepath.Clean(base)}
}

// Join resolves parts below the root directory.
func (r *Root) Join(parts ...string) string {
	joined := filepath.Join(append([]string{r.base}, parts...)...)
	if !strings.HasPrefix(joined, filepath.Clean(r.base)+string(os.PathSeparator)) && joined != filepath.Clean(r.base) {
		return filepath.Join(r.base, "..", "escaped", strings.Join(parts, "_"))
	}
	return joined
}

// WriteJSON atomically persists v at path (relative to root).
func (r *Root) WriteJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("store: encode %s: %w", path, err)
	}
	return writeFileAtomic(r.Join(path), append(data, '\n'))
}

// ReadJSON loads v from path (relative to root).
func (r *Root) ReadJSON(path string, v any) error {
	data, err := os.ReadFile(r.Join(path))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return fmt.Errorf("store: read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("store: decode %s: %w", path, err)
	}
	return nil
}

// Exists reports whether a relative path exists below the root.
func (r *Root) Exists(path string) bool {
	_, err := os.Stat(r.Join(path))
	return err == nil
}

// ListDir returns the sorted file names below a relative directory.
func (r *Root) ListDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(r.Join(dir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("store: list %s: %w", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Remove deletes a relative path below the root.
func (r *Root) Remove(path string) error {
	if err := os.Remove(r.Join(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("store: remove %s: %w", path, err)
	}
	return nil
}

// WriteFile writes raw bytes atomically at a relative path.
func (r *Root) WriteFile(path string, data []byte) error {
	return writeFileAtomic(r.Join(path), data)
}

// ReadFile returns raw bytes from a relative path.
func (r *Root) ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(r.Join(path))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("store: read %s: %w", path, err)
	}
	return data, nil
}

// IsNotFound reports whether err is a missing-record error.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}
