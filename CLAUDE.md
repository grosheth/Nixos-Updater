# NixOS Updater Project - Context from Previous Session

## Overview
Converting a complex Bash script (`scripts/system-update.sh`) to Go for better maintainability, error handling, and reliability.

## Current Bash Script Location
- **Path**: `/home/salledelavage/nixos/scripts/system-update.sh`
- **Size**: ~650 lines of Bash
- **Status**: Working but has reliability issues with error handling and user interaction

## Project Goals
Create a Go-based NixOS system updater that performs:
1. **Flake Updates**: Update system and home flake inputs
2. **NixOS Rebuild**: Always rebuild the NixOS system 
3. **Home Manager Rebuild**: Always rebuild Home Manager configuration
4. Good looking

## Key Requirements (from user feedback)
- **NO** nix channel updates (user specifically requested removal)
- **Smart rebuilds** - Skip NixOS and Home Manager rebuilds when no changes are detected
- **Flake-focused**: Only update flakes, no traditional channels
- **Reliable**: No hanging on user input or complex interactive debugging

## Current Script Functionality to Port
### Core Operations (in order)
1. Update system flake inputs (if `/etc/nixos/flake.nix` exists)
2. Update home flake inputs (if `/home/salledelavage/nixos/flake.nix` exists)
3. Rebuild NixOS system (`sudo nixos-rebuild switch`)
4. Rebuild Home Manager (`home-manager switch`)

### Features to Port
- **Progress tracking** with step counting
- **Rollback system** - save generation info before changes
- **Retry logic** - up to 5 attempts per command
- **Comprehensive logging** - timestamped logs to state directory
- **Animated banner and progress bars** (simplified in Go)
- **Error handling** without interactive prompts
- **Use custom terminal art library** ARTTUI

### Current Issues in Bash Script
- **Hanging on errors** - `debug_with_claude` function waits for user input
- **Complex error handling** - retry logic is error-prone
- **Progress bar display issues** - raw escape codes showing
- **Process management** - subprocess handling is fragile
- **Maintenance burden** - 650+ lines of bash with complex formatting

## System Environment
- **OS**: NixOS with flakes enabled
- **User config**: `/home/salledelavage/nixos/` (home flake)
- **System config**: `/etc/nixos/` (system flake)
- **State directory**: `/home/salledelavage/.nixos-update-state/`
- **Dependencies**: Uses `jq` for JSON manipulation, `sudo` for system operations

## Commands Currently Executed
```bash
# System flake update
(cd /etc/nixos && sudo nix flake update)

# Home flake update  
(cd /home/salledelavage/nixos && nix flake update)

# System rebuild
sudo nixos-rebuild switch

# Home Manager rebuild
home-manager switch
```

## State Management
- **Logs**: Timestamped files in `~/.nixos-update-state/`
- **Rollback info**: JSON file with generation numbers and git commits
- **Last hashes**: File change detection (may not be needed in Go version)

## Go Implementation Benefits
- **Better error handling** - no hanging on failures
- **Structured configuration** - JSON/YAML config files
- **Clean progress tracking** - proper terminal UI libraries
- **Single binary** - easy distribution and execution
- **Built-in JSON** - no external `jq` dependency
- **Process management** - proper timeout and subprocess handling
- **Testing** - unit tests for all functionality

## Next Steps
1. Create new Go project "nixos-updater"
2. Design configuration structure
3. Implement core update operations
4. Add progress tracking and logging
5. Implement rollback functionality
6. Add comprehensive error handling
7. Create single binary for easy deployment

## Notes
- User wants minimal dependencies and clean execution
- Focus on reliability over fancy UI
- Should work in automated environments (no interactive prompts)
- Consider making it configurable for different NixOS setups
