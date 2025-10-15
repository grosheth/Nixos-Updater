package rollback

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type GenerationInfo struct {
	Timestamp         time.Time `json:"timestamp"`
	NixOSGeneration   int       `json:"nixos_generation"`
	HomeGeneration    int       `json:"home_generation"`
	SystemCommit      string    `json:"system_commit,omitempty"`
	HomeCommit        string    `json:"home_commit,omitempty"`
	PreUpdateHash     string    `json:"pre_update_hash"`
}

type RollbackManager struct {
	stateDir        string
	systemFlakePath string
	homeFlakePath   string
}

func NewRollbackManager(stateDir, systemFlakePath, homeFlakePath string) *RollbackManager {
	return &RollbackManager{
		stateDir:        stateDir,
		systemFlakePath: systemFlakePath,
		homeFlakePath:   homeFlakePath,
	}
}

func (r *RollbackManager) SaveCurrentState() (*GenerationInfo, error) {
	info := &GenerationInfo{
		Timestamp: time.Now(),
	}

	nixosGen, err := r.getCurrentNixOSGeneration()
	if err != nil {
		return nil, err
	}
	info.NixOSGeneration = nixosGen

	homeGen, err := r.getCurrentHomeGeneration()
	if err != nil {
		return nil, err
	}
	info.HomeGeneration = homeGen

	if systemCommit, err := r.getGitCommit(r.systemFlakePath); err == nil {
		info.SystemCommit = systemCommit
	}

	if homeCommit, err := r.getGitCommit(r.homeFlakePath); err == nil {
		info.HomeCommit = homeCommit
	}

	info.PreUpdateHash = r.generateStateHash()

	if err := r.saveGenerationInfo(info); err != nil {
		return nil, err
	}

	return info, nil
}

func (r *RollbackManager) getCurrentNixOSGeneration() (int, error) {
	cmd := exec.Command("nixos-rebuild", "list-generations")
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "(current)") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				return strconv.Atoi(fields[0])
			}
		}
	}

	return 0, nil
}

func (r *RollbackManager) getCurrentHomeGeneration() (int, error) {
	cmd := exec.Command("home-manager", "generations")
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 && lines[0] != "" {
		fields := strings.Fields(lines[0])
		if len(fields) > 2 {
			genStr := strings.TrimPrefix(fields[2], "id:")
			return strconv.Atoi(genStr)
		}
	}

	return 0, nil
}

func (r *RollbackManager) getGitCommit(path string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

func (r *RollbackManager) generateStateHash() string {
	return time.Now().Format("20060102150405")
}

func (r *RollbackManager) saveGenerationInfo(info *GenerationInfo) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}

	filename := filepath.Join(r.stateDir, "rollback_info.json")
	return os.WriteFile(filename, data, 0644)
}

func (r *RollbackManager) LoadLastState() (*GenerationInfo, error) {
	filename := filepath.Join(r.stateDir, "rollback_info.json")
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var info GenerationInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}

	return &info, nil
}

func (r *RollbackManager) RollbackToGeneration(info *GenerationInfo) error {
	if err := r.rollbackNixOS(info.NixOSGeneration); err != nil {
		return err
	}

	if err := r.rollbackHomeManager(info.HomeGeneration); err != nil {
		return err
	}

	return nil
}

func (r *RollbackManager) rollbackNixOS(generation int) error {
	cmd := exec.Command("sudo", "nixos-rebuild", "switch", "--rollback")
	return cmd.Run()
}

func (r *RollbackManager) rollbackHomeManager(generation int) error {
	cmd := exec.Command("home-manager", "switch", "--rollback")
	return cmd.Run()
}