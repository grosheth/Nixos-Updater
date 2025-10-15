package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewDefaultConfig(t *testing.T) {
	cfg := NewDefaultConfig()
	
	if cfg.MaxRetries != 5 {
		t.Errorf("Expected MaxRetries to be 5, got %d", cfg.MaxRetries)
	}
	
	if cfg.LogLevel != "info" {
		t.Errorf("Expected LogLevel to be 'info', got %s", cfg.LogLevel)
	}
	
	if !cfg.EnableRollback {
		t.Error("Expected EnableRollback to be true")
	}
	
	if cfg.SystemFlakePath != "/etc/nixos" {
		t.Errorf("Expected SystemFlakePath to be '/etc/nixos', got %s", cfg.SystemFlakePath)
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	
	configPath := filepath.Join(tempDir, "config.json")
	
	originalConfig := &Config{
		SystemFlakePath: "/test/system",
		HomeFlakePath:   "/test/home",
		StateDir:        "/test/state",
		MaxRetries:      3,
		LogLevel:        "debug",
		EnableRollback:  false,
	}
	
	if err := originalConfig.Save(configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}
	
	loadedConfig, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	
	if loadedConfig.SystemFlakePath != originalConfig.SystemFlakePath {
		t.Errorf("SystemFlakePath mismatch: expected %s, got %s", 
			originalConfig.SystemFlakePath, loadedConfig.SystemFlakePath)
	}
	
	if loadedConfig.MaxRetries != originalConfig.MaxRetries {
		t.Errorf("MaxRetries mismatch: expected %d, got %d", 
			originalConfig.MaxRetries, loadedConfig.MaxRetries)
	}
	
	if loadedConfig.EnableRollback != originalConfig.EnableRollback {
		t.Errorf("EnableRollback mismatch: expected %t, got %t", 
			originalConfig.EnableRollback, loadedConfig.EnableRollback)
	}
}

func TestLoadConfigNonExistent(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/path/config.json")
	if err != nil {
		t.Fatalf("Expected no error for non-existent config, got: %v", err)
	}
	
	defaultCfg := NewDefaultConfig()
	if cfg.MaxRetries != defaultCfg.MaxRetries {
		t.Errorf("Expected default MaxRetries %d, got %d", defaultCfg.MaxRetries, cfg.MaxRetries)
	}
}