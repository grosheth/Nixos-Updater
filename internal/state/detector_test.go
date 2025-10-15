package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewChangeDetector(t *testing.T) {
	stateDir := "/test/state"
	systemPath := "/test/system"
	homePath := "/test/home"

	detector := NewChangeDetector(stateDir, systemPath, homePath)

	if detector.stateDir != stateDir {
		t.Errorf("Expected stateDir %s, got %s", stateDir, detector.stateDir)
	}
	if detector.systemFlakePath != systemPath {
		t.Errorf("Expected systemFlakePath %s, got %s", systemPath, detector.systemFlakePath)
	}
	if detector.homeFlakePath != homePath {
		t.Errorf("Expected homeFlakePath %s, got %s", homePath, detector.homeFlakePath)
	}
}

func TestFlakeStateOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	detector := NewChangeDetector(tempDir, "/nonexistent", "/nonexistent")

	state := &FlakeState{
		SystemFlakeLock: "test-system-lock",
		HomeFlakeLock:   "test-home-lock",
		SystemHash:      "hash1",
		HomeHash:        "hash2",
	}

	if err := detector.SaveState(state); err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	loadedState, err := detector.LoadPreviousState()
	if err != nil {
		t.Fatalf("Failed to load state: %v", err)
	}

	if loadedState.SystemFlakeLock != state.SystemFlakeLock {
		t.Errorf("SystemFlakeLock mismatch: expected %s, got %s",
			state.SystemFlakeLock, loadedState.SystemFlakeLock)
	}
	if loadedState.HomeFlakeLock != state.HomeFlakeLock {
		t.Errorf("HomeFlakeLock mismatch: expected %s, got %s",
			state.HomeFlakeLock, loadedState.HomeFlakeLock)
	}
	if loadedState.SystemHash != state.SystemHash {
		t.Errorf("SystemHash mismatch: expected %s, got %s",
			state.SystemHash, loadedState.SystemHash)
	}
	if loadedState.HomeHash != state.HomeHash {
		t.Errorf("HomeHash mismatch: expected %s, got %s",
			state.HomeHash, loadedState.HomeHash)
	}
}

func TestLoadPreviousStateNonExistent(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	detector := NewChangeDetector(tempDir, "/nonexistent", "/nonexistent")

	state, err := detector.LoadPreviousState()
	if err != nil {
		t.Fatalf("Expected no error for non-existent state, got: %v", err)
	}

	if state.SystemFlakeLock != "" || state.HomeFlakeLock != "" {
		t.Error("Expected empty state for non-existent file")
	}
}

func TestHasChanges(t *testing.T) {
	detector := NewChangeDetector("/test", "/test", "/test")

	before := &FlakeState{
		SystemHash: "hash1",
		HomeHash:   "hash2",
	}

	afterSame := &FlakeState{
		SystemHash: "hash1",
		HomeHash:   "hash2",
	}

	afterSystemChanged := &FlakeState{
		SystemHash: "hash1-changed",
		HomeHash:   "hash2",
	}

	afterHomeChanged := &FlakeState{
		SystemHash: "hash1",
		HomeHash:   "hash2-changed",
	}

	if detector.HasSystemChanges(before, afterSame) {
		t.Error("Expected no system changes when hashes are same")
	}

	if detector.HasHomeChanges(before, afterSame) {
		t.Error("Expected no home changes when hashes are same")
	}

	if !detector.HasSystemChanges(before, afterSystemChanged) {
		t.Error("Expected system changes when system hash differs")
	}

	if detector.HasHomeChanges(before, afterSystemChanged) {
		t.Error("Expected no home changes when only system hash differs")
	}

	if detector.HasSystemChanges(before, afterHomeChanged) {
		t.Error("Expected no system changes when only home hash differs")
	}

	if !detector.HasHomeChanges(before, afterHomeChanged) {
		t.Error("Expected home changes when home hash differs")
	}
}

func TestHashString(t *testing.T) {
	detector := NewChangeDetector("/test", "/test", "/test")

	hash1 := detector.hashString("content1")
	hash2 := detector.hashString("content2")
	hash3 := detector.hashString("content1")

	if hash1 == hash2 {
		t.Error("Expected different hashes for different content")
	}

	if hash1 != hash3 {
		t.Error("Expected same hashes for same content")
	}

	if len(hash1) != 64 {
		t.Errorf("Expected 64-character hash, got %d characters", len(hash1))
	}
}

func TestFlakeExists(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	systemPath := filepath.Join(tempDir, "system")
	homePath := filepath.Join(tempDir, "home")

	detector := NewChangeDetector(tempDir, systemPath, homePath)

	if detector.systemFlakeExists() {
		t.Error("Expected systemFlakeExists to be false for non-existent path")
	}
	if detector.homeFlakeExists() {
		t.Error("Expected homeFlakeExists to be false for non-existent path")
	}

	os.MkdirAll(systemPath, 0755)
	os.MkdirAll(homePath, 0755)

	os.WriteFile(filepath.Join(systemPath, "flake.nix"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(homePath, "flake.nix"), []byte("{}"), 0644)

	if !detector.systemFlakeExists() {
		t.Error("Expected systemFlakeExists to be true for existing flake.nix")
	}
	if !detector.homeFlakeExists() {
		t.Error("Expected homeFlakeExists to be true for existing flake.nix")
	}
}