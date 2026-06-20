package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	SettingsDir   string `json:"settings_dir"`
	SymlinkTarget string `json:"symlink_target"`
}

func DefaultConfig() *Config {
	return &Config{
		SettingsDir:   "~/claude-settings",
		SymlinkTarget: "~/.claude/settings.local.json",
	}
}

func ConfigPath() string {
	home := os.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return filepath.Join(home, ".config", "cc-set-tui", "config.json")
}

func Load() (*Config, error) {
	data, err := os.ReadFile(ConfigPath())
	if os.IsNotExist(err) {
		return DefaultConfig(), nil
	}
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig()
	return cfg, json.Unmarshal(data, cfg)
}

func (c *Config) Save() error {
	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (c *Config) ExpandedSettingsDir() string {
	return expandHome(c.SettingsDir)
}

func (c *Config) ExpandedSymlinkTarget() string {
	return expandHome(c.SymlinkTarget)
}

func expandHome(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home := os.Getenv("HOME")
		if home == "" {
			home, _ = os.UserHomeDir()
		}
		return filepath.Join(home, path[1:])
	}
	return path
}
