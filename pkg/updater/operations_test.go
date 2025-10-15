package updater

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewUpdateOperations(t *testing.T) {
	systemPath := "/test/system"
	homePath := "/test/home"
	
	ops := NewUpdateOperations(systemPath, homePath)
	
	if ops.SystemFlakePath != systemPath {
		t.Errorf("Expected SystemFlakePath %s, got %s", systemPath, ops.SystemFlakePath)
	}
	
	if ops.HomeFlakePath != homePath {
		t.Errorf("Expected HomeFlakePath %s, got %s", homePath, ops.HomeFlakePath)
	}
}

func TestGetOperationsWithoutFlakes(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	
	systemPath := filepath.Join(tempDir, "system")
	homePath := filepath.Join(tempDir, "home")
	
	ops := NewUpdateOperations(systemPath, homePath)
	operations := ops.GetOperations()
	
	expectedOps := 0
	if len(operations) != expectedOps {
		t.Errorf("Expected %d operations, got %d", expectedOps, len(operations))
	}
}

func TestGetOperationsWithFlakes(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	
	systemPath := filepath.Join(tempDir, "system")
	homePath := filepath.Join(tempDir, "home")
	
	os.MkdirAll(systemPath, 0755)
	os.MkdirAll(homePath, 0755)
	
	systemFlake := filepath.Join(systemPath, "flake.nix")
	homeFlake := filepath.Join(homePath, "flake.nix")
	
	os.WriteFile(systemFlake, []byte("{}"), 0644)
	os.WriteFile(homeFlake, []byte("{}"), 0644)
	
	ops := NewUpdateOperations(systemPath, homePath)
	operations := ops.GetOperations()
	
	expectedOps := 2
	if len(operations) != expectedOps {
		t.Errorf("Expected %d operations, got %d", expectedOps, len(operations))
	}
	
	expectedNames := []string{
		"rebuild-nixos",
		"rebuild-home-manager",
	}
	
	for i, op := range operations {
		if op.Name != expectedNames[i] {
			t.Errorf("Expected operation %s at index %d, got %s", expectedNames[i], i, op.Name)
		}
	}
}

func TestOperationProperties(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	
	systemPath := filepath.Join(tempDir, "system")
	os.MkdirAll(systemPath, 0755)
	os.WriteFile(filepath.Join(systemPath, "flake.nix"), []byte("{}"), 0644)
	
	ops := NewUpdateOperations(systemPath, "/nonexistent")
	operations := ops.GetOperations()
	
	if len(operations) == 0 {
		t.Fatal("Expected at least one operation")
	}
	
	systemRebuildOp := operations[0]
	if systemRebuildOp.Name != "rebuild-nixos" {
		t.Errorf("Expected first operation to be rebuild-nixos, got %s", systemRebuildOp.Name)
	}
	
	if systemRebuildOp.Command != "sudo" {
		t.Errorf("Expected command to be 'sudo', got %s", systemRebuildOp.Command)
	}
	
	if !systemRebuildOp.RequiresSudo {
		t.Error("Expected RequiresSudo to be true for nixos rebuild")
	}
}

func TestSkippedOperations(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "nixos-updater-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)
	
	systemPath := filepath.Join(tempDir, "system")
	homePath := filepath.Join(tempDir, "home")
	
	os.MkdirAll(systemPath, 0755)
	os.MkdirAll(homePath, 0755)
	os.WriteFile(filepath.Join(systemPath, "flake.nix"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(homePath, "flake.nix"), []byte("{}"), 0644)
	
	ops := NewUpdateOperations(systemPath, homePath)
	ops.SetChangeStatus(false, false)
	
	skipped := ops.GetSkippedOperations()
	if len(skipped) != 2 {
		t.Errorf("Expected 2 skipped operations, got %d", len(skipped))
	}
	
	operations := ops.GetOperations()
	if len(operations) != 0 {
		t.Errorf("Expected 0 operations when no changes, got %d", len(operations))
	}
}