package symlink_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sries74/cc-set-tui/internal/symlink"
)

func TestActivateValidJSON(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "settings.json")
	target := filepath.Join(dir, "link.json")

	if err := os.WriteFile(src, []byte(`{"key":"val"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := symlink.Activate(src, target); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	dest, err := os.Readlink(target)
	if err != nil {
		t.Fatalf("Readlink: %v", err)
	}
	if dest != src {
		t.Errorf("got %q want %q", dest, src)
	}
}

func TestActivateInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bad.json")
	target := filepath.Join(dir, "link.json")

	if err := os.WriteFile(src, []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := symlink.Activate(src, target); err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
	// Verify symlink was NOT created
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Error("symlink should not exist after invalid JSON error")
	}
}

func TestReadActiveNoLink(t *testing.T) {
	dir := t.TempDir()
	result := symlink.ReadActive(filepath.Join(dir, "nonexistent.json"))
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestReadActive(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "my-settings.json")
	target := filepath.Join(dir, "link.json")
	if err := os.WriteFile(src, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := symlink.Activate(src, target); err != nil {
		t.Fatal(err)
	}

	got := symlink.ReadActive(target)
	if got != "my-settings.json" {
		t.Errorf("got %q want my-settings.json", got)
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := symlink.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("file should not exist after Remove")
	}
	// Remove of nonexistent should not error
	if err := symlink.Remove(path); err != nil {
		t.Errorf("second Remove: %v", err)
	}
}
