package updater

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

type Operation struct {
	Name        string
	Description string
	Command     string
	Args        []string
	WorkingDir  string
	RequiresSudo bool
}

type UpdateOperations struct {
	SystemFlakePath string
	HomeFlakePath   string
	SystemChanged   bool
	HomeChanged     bool
}

func NewUpdateOperations(systemFlakePath, homeFlakePath string) *UpdateOperations {
	return &UpdateOperations{
		SystemFlakePath: systemFlakePath,
		HomeFlakePath:   homeFlakePath,
		SystemChanged:   true,
		HomeChanged:     true,
	}
}

func (u *UpdateOperations) SetChangeStatus(systemChanged, homeChanged bool) {
	u.SystemChanged = systemChanged
	u.HomeChanged = homeChanged
}

func (u *UpdateOperations) GetOperations() []Operation {
	var ops []Operation

	if u.SystemChanged && u.systemFlakeExists() {
		ops = append(ops, Operation{
			Name:         "rebuild-nixos",
			Description:  "Rebuilding NixOS system",
			Command:      "sudo",
			Args:         []string{"nixos-rebuild", "switch"},
			RequiresSudo: true,
		})
	}

	if u.HomeChanged && u.homeFlakeExists() {
		ops = append(ops, Operation{
			Name:        "rebuild-home-manager",
			Description: "Rebuilding Home Manager configuration",
			Command:     "home-manager",
			Args:        []string{"switch"},
		})
	}

	return ops
}

func (u *UpdateOperations) GetSkippedOperations() []string {
	var skipped []string

	if !u.SystemChanged && u.systemFlakeExists() {
		skipped = append(skipped, "NixOS rebuild (no changes detected)")
	}

	if !u.HomeChanged && u.homeFlakeExists() {
		skipped = append(skipped, "Home Manager rebuild (no changes detected)")
	}

	return skipped
}

func (u *UpdateOperations) systemFlakeExists() bool {
	flakePath := filepath.Join(u.SystemFlakePath, "flake.nix")
	_, err := os.Stat(flakePath)
	return err == nil
}

func (u *UpdateOperations) homeFlakeExists() bool {
	flakePath := filepath.Join(u.HomeFlakePath, "flake.nix")
	_, err := os.Stat(flakePath)
	return err == nil
}

func ExecuteOperation(ctx context.Context, op Operation) error {
	cmd := exec.CommandContext(ctx, op.Command, op.Args...)
	
	if op.WorkingDir != "" {
		cmd.Dir = op.WorkingDir
	}
	
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Run()
}