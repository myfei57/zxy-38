package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// safeSegment rejects path segments that could escape the store root.
func safeSegment(segment string) error {
	if segment == "" || segment == "." || segment == ".." {
		return fmt.Errorf("store: unsafe path segment %q", segment)
	}
	if strings.ContainsAny(segment, `/\`) {
		return fmt.Errorf("store: segment %q contains a separator", segment)
	}
	return nil
}

// EnsureSegments validates that every part is a plain file-name segment and
// creates the directory chain below root.
func EnsureSegments(root *Root, parts ...string) (string, error) {
	for _, part := range parts {
		if err := safeSegment(part); err != nil {
			return "", err
		}
	}
	path := root.Join(parts...)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", fmt.Errorf("store: create %s: %w", path, err)
	}
	return filepath.Clean(path), nil
}
