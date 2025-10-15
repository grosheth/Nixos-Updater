package state

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ChangeDetector struct {
	stateDir        string
	systemFlakePath string
	homeFlakePath   string
}

type FlakeState struct {
	SystemFlakeLock string `json:"system_flake_lock"`
	HomeFlakeLock   string `json:"home_flake_lock"`
	SystemHash      string `json:"system_hash"`
	HomeHash        string `json:"home_hash"`
}

func NewChangeDetector(stateDir, systemFlakePath, homeFlakePath string) *ChangeDetector {
	return &ChangeDetector{
		stateDir:        stateDir,
		systemFlakePath: systemFlakePath,
		homeFlakePath:   homeFlakePath,
	}
}

func (cd *ChangeDetector) GetCurrentState() (*FlakeState, error) {
	state := &FlakeState{}

	if cd.systemFlakeExists() {
		lockContent, err := cd.readFlakeLock(cd.systemFlakePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read system flake.lock: %w", err)
		}
		state.SystemFlakeLock = lockContent
		state.SystemHash = cd.hashString(lockContent)
	}

	if cd.homeFlakeExists() {
		lockContent, err := cd.readFlakeLock(cd.homeFlakePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read home flake.lock: %w", err)
		}
		state.HomeFlakeLock = lockContent
		state.HomeHash = cd.hashString(lockContent)
	}

	return state, nil
}

func (cd *ChangeDetector) SaveState(state *FlakeState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	stateFile := filepath.Join(cd.stateDir, "flake_state.json")
	return os.WriteFile(stateFile, data, 0644)
}

func (cd *ChangeDetector) LoadPreviousState() (*FlakeState, error) {
	stateFile := filepath.Join(cd.stateDir, "flake_state.json")
	
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		return &FlakeState{}, nil
	}

	data, err := os.ReadFile(stateFile)
	if err != nil {
		return nil, err
	}

	var state FlakeState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

func (cd *ChangeDetector) HasSystemChanges(before, after *FlakeState) bool {
	return before.SystemHash != after.SystemHash
}

func (cd *ChangeDetector) HasHomeChanges(before, after *FlakeState) bool {
	return before.HomeHash != after.HomeHash
}

func (cd *ChangeDetector) CheckForUpdates() (systemUpdated, homeUpdated bool, err error) {
	beforeState, err := cd.LoadPreviousState()
	if err != nil {
		return false, false, fmt.Errorf("failed to load previous state: %w", err)
	}

	systemUpdated, err = cd.updateSystemFlake()
	if err != nil {
		return false, false, fmt.Errorf("failed to update system flake: %w", err)
	}

	homeUpdated, err = cd.updateHomeFlake()
	if err != nil {
		return false, false, fmt.Errorf("failed to update home flake: %w", err)
	}

	afterState, err := cd.GetCurrentState()
	if err != nil {
		return false, false, fmt.Errorf("failed to get current state: %w", err)
	}

	actualSystemChanges := cd.HasSystemChanges(beforeState, afterState)
	actualHomeChanges := cd.HasHomeChanges(beforeState, afterState)

	if err := cd.SaveState(afterState); err != nil {
		return false, false, fmt.Errorf("failed to save current state: %w", err)
	}

	return actualSystemChanges, actualHomeChanges, nil
}

func (cd *ChangeDetector) updateSystemFlake() (bool, error) {
	if !cd.systemFlakeExists() {
		return false, nil
	}

	cmd := exec.Command("sudo", "nix", "flake", "update")
	cmd.Dir = cd.systemFlakePath
	return true, cmd.Run()
}

func (cd *ChangeDetector) updateHomeFlake() (bool, error) {
	if !cd.homeFlakeExists() {
		return false, nil
	}

	cmd := exec.Command("nix", "flake", "update")
	cmd.Dir = cd.homeFlakePath
	return true, cmd.Run()
}

func (cd *ChangeDetector) systemFlakeExists() bool {
	flakePath := filepath.Join(cd.systemFlakePath, "flake.nix")
	_, err := os.Stat(flakePath)
	return err == nil
}

func (cd *ChangeDetector) homeFlakeExists() bool {
	flakePath := filepath.Join(cd.homeFlakePath, "flake.nix")
	_, err := os.Stat(flakePath)
	return err == nil
}

func (cd *ChangeDetector) readFlakeLock(flakePath string) (string, error) {
	lockPath := filepath.Join(flakePath, "flake.lock")
	
	if _, err := os.Stat(lockPath); os.IsNotExist(err) {
		return "", nil
	}

	file, err := os.Open(lockPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(content)), nil
}

func (cd *ChangeDetector) hashString(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}