package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"nixos-updater/internal/retry"
	"nixos-updater/internal/state"
	"nixos-updater/pkg/config"
	"nixos-updater/pkg/logger"
	"nixos-updater/pkg/rollback"
	"nixos-updater/pkg/ui"
	"nixos-updater/pkg/updater"
)


func main() {
	var (
		configPath = flag.String("config", "", "Path to configuration file")
		logLevel   = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
		noRollback = flag.Bool("no-rollback", false, "Disable rollback functionality")
		dryRun     = flag.Bool("dry-run", false, "Show what would be done without executing")
	)
	flag.Parse()

	if err := run(*configPath, *logLevel, *noRollback, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, logLevel string, noRollback, dryRun bool) error {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := cfg.EnsureDirectories(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	level := parseLogLevel(logLevel)
	log, err := logger.NewLogger(cfg.StateDir, level)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}
	defer log.Close()

	ui := ui.NewARTTUI()
	ui.ShowBanner()

	log.Info("Starting NixOS system update")

	var rollbackInfo *rollback.GenerationInfo
	if !noRollback && cfg.EnableRollback {
		ui.ShowInfo("Saving current system state for rollback...")
		rm := rollback.NewRollbackManager(cfg.StateDir, cfg.SystemFlakePath, cfg.HomeFlakePath)
		rollbackInfo, err = rm.SaveCurrentState()
		if err != nil {
			log.Warn("Failed to save rollback state: %v", err)
			ui.ShowWarning("Could not save rollback state")
		} else {
			log.Info("Rollback state saved")
			ui.ShowSuccess("Rollback state saved")
		}
	}

	ui.ShowSpinner("Analyzing flake configurations and checking for updates")
	detector := state.NewChangeDetector(cfg.StateDir, cfg.SystemFlakePath, cfg.HomeFlakePath)
	systemChanged, homeChanged, err := detector.CheckForUpdates()
	if err != nil {
		log.Error("Failed to check for updates: %v", err)
		return fmt.Errorf("failed to check for updates: %w", err)
	}

	log.Info("Update check completed - System changed: %t, Home changed: %t", systemChanged, homeChanged)

	ops := updater.NewUpdateOperations(cfg.SystemFlakePath, cfg.HomeFlakePath)
	ops.SetChangeStatus(systemChanged, homeChanged)
	operations := ops.GetOperations()
	skippedOps := ops.GetSkippedOperations()

	for _, skipped := range skippedOps {
		ui.ShowSkipped(skipped)
	}

	if len(operations) == 0 {
		ui.ShowFinalSummary(true, "No rebuilds needed - system is up to date!")
		log.Info("No rebuilds needed - system is up to date")
		return nil
	}

	if dryRun {
		ui.ShowInfo("DRY RUN MODE - No changes will be made")
		for i, op := range operations {
			ui.ShowStep(i+1, len(operations), op.Name, op.Description)
			fmt.Printf("Would execute: %s %s\n", op.Command, fmt.Sprintf("%v", op.Args))
		}
		for _, skipped := range skippedOps {
			ui.ShowSkipped(fmt.Sprintf("Would skip: %s", skipped))
		}
		return nil
	}

	retryConfig := retry.NewConfig(cfg.MaxRetries)
	ctx := context.Background()

	// Show operation overview with enhanced visuals
	if len(operations) > 0 {
		operationDescriptions := make([]string, len(operations))
		for i, op := range operations {
			operationDescriptions[i] = op.Description
		}
		ui.ShowOperationOverview(operationDescriptions)
		
		// Initialize status tracking for live progress
		operationNames := make([]string, len(operations))
		operationStatuses := make([]string, len(operations))
		for i, op := range operations {
			operationNames[i] = op.Description
			operationStatuses[i] = "pending"
		}
		
		// Show initial status list
		ui.ShowLiveProgressStatus(operationNames, operationStatuses)
	}

	// Initialize operation statuses if not already done
	operationNames := make([]string, len(operations))
	operationStatuses := make([]string, len(operations))
	for i, op := range operations {
		operationNames[i] = op.Description
		operationStatuses[i] = "pending"
	}

	for i, op := range operations {
		// Update status to running
		operationStatuses[i] = "running"
		ui.ShowLiveProgressStatus(operationNames, operationStatuses)

		start := time.Now()
		log.LogOperationStart(op.Name, op.Description)

		err := retry.Execute(ctx, retryConfig, func() error {
			return updater.ExecuteOperation(ctx, op)
		})

		duration := time.Since(start)

		if err != nil {
			// Update status to failed
			operationStatuses[i] = "failed"
			ui.ShowLiveProgressStatus(operationNames, operationStatuses)
			
			log.LogOperationFailure(op.Name, err, duration)
			ui.ShowError(fmt.Sprintf("Operation failed: %s", err))

			if rollbackInfo != nil && !noRollback {
				ui.ShowSpinner("Attempting system rollback")
				rm := rollback.NewRollbackManager(cfg.StateDir, cfg.SystemFlakePath, cfg.HomeFlakePath)
				if rollbackErr := rm.RollbackToGeneration(rollbackInfo); rollbackErr != nil {
					log.Error("Rollback failed: %v", rollbackErr)
					ui.ShowError(fmt.Sprintf("Rollback failed: %v", rollbackErr))
				} else {
					log.Info("Rollback completed successfully")
					ui.ShowSuccess("System rolled back to previous state")
				}
			}

			ui.ShowFinalSummary(false, fmt.Sprintf("Update failed at step %d: %v", i+1, err))
			return fmt.Errorf("update failed at step %d: %w", i+1, err)
		}

		// Update status to completed
		operationStatuses[i] = "completed"
		ui.ShowLiveProgressStatus(operationNames, operationStatuses)
		
		log.LogOperationSuccess(op.Name, duration)
		time.Sleep(500 * time.Millisecond) // Brief pause to show completion
	}

	ui.ShowProgress(len(operations), len(operations), "All operations completed")
	ui.ShowFinalSummary(true, "NixOS system update completed successfully!")
	log.Info("NixOS system update completed successfully")

	return nil
}

func loadConfig(configPath string) (*config.Config, error) {
	if configPath == "" {
		homeDir, _ := os.UserHomeDir()
		configPath = filepath.Join(homeDir, ".config", "nixos-updater", "config.json")
	}

	return config.LoadConfig(configPath)
}

func parseLogLevel(level string) logger.Level {
	switch level {
	case "debug":
		return logger.DEBUG
	case "info":
		return logger.INFO
	case "warn":
		return logger.WARN
	case "error":
		return logger.ERROR
	default:
		return logger.INFO
	}
}