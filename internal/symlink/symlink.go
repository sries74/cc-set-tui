package symlink

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Activate validates src as JSON, then creates or replaces the symlink at target.
func Activate(src, target string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	if !json.Valid(data) {
		return fmt.Errorf("%s is not valid JSON", filepath.Base(src))
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create target parent: %w", err)
	}
	_ = os.Remove(target) // remove existing link or file
	return os.Symlink(src, target)
}

// ReadActive returns the base filename pointed to by the symlink at target, or "".
func ReadActive(target string) string {
	dest, err := os.Readlink(target)
	if err != nil {
		return ""
	}
	return filepath.Base(dest)
}

// Remove deletes path, ignoring "not exist" errors.
func Remove(path string) error {
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
