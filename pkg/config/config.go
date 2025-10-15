package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	SystemFlakePath string `json:"system_flake_path"`
	HomeFlakePath   string `json:"home_flake_path"`
	StateDir        string `json:"state_dir"`
	MaxRetries      int    `json:"max_retries"`
	LogLevel        string `json:"log_level"`
	EnableRollback  bool   `json:"enable_rollback"`
}

func NewDefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	return &Config{
		SystemFlakePath: "/etc/nixos",
		HomeFlakePath:   filepath.Join(homeDir, "nixos"),
		StateDir:        filepath.Join(homeDir, ".nixos-update-state"),
		MaxRetries:      5,
		LogLevel:        "info",
		EnableRollback:  true,
	}
}

func LoadConfig(path string) (*Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return NewDefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func (c *Config) EnsureDirectories() error {
	return os.MkdirAll(c.StateDir, 0755)
}