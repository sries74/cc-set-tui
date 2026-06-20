package config_test

import (
	"path/filepath"
	"testing"

	"github.com/sries74/cc-set-tui/internal/config"
)

func TestDefaultConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	if cfg.SettingsDir == "" {
		t.Error("expected non-empty SettingsDir")
	}
	if cfg.SymlinkTarget == "" {
		t.Error("expected non-empty SymlinkTarget")
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SettingsDir != "~/claude-settings" {
		t.Errorf("got %q, want ~/claude-settings", cfg.SettingsDir)
	}
}

func TestSaveAndLoad(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &config.Config{
		SettingsDir:   "~/my-settings",
		SymlinkTarget: "~/.claude/settings.local.json",
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.SettingsDir != cfg.SettingsDir {
		t.Errorf("SettingsDir: got %q want %q", loaded.SettingsDir, cfg.SettingsDir)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := &config.Config{SettingsDir: "~/foo", SymlinkTarget: "~/bar"}
	if got := cfg.ExpandedSettingsDir(); got != filepath.Join(home, "foo") {
		t.Errorf("got %q want %q", got, filepath.Join(home, "foo"))
	}
}
