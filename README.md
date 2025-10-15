# NixOS Updater

A Go-based NixOS system updater that replaces the complex Bash script with better maintainability, error handling, and reliability.

## Features

- 🚀 **Flake-focused updates**: Updates system and home flake inputs only (no channels)
- 🧠 **Smart rebuilds**: Only rebuilds when changes are detected in flake.lock files
- 🎨 **Beautiful UI**: Real ARTTUI library integration with ASCII art, colors, and animations
- 🔧 **Robust error handling**: Retry logic with exponential backoff
- 📊 **Comprehensive logging**: Timestamped logs with configurable levels
- 🔄 **Rollback support**: Automatic state saving and rollback on failures
- ⚙️ **Configurable**: JSON-based configuration with sensible defaults
- 🧪 **Well-tested**: Unit tests for core functionality

## Installation

```bash
go build -o nixos-updater ./cmd/nixos-updater
sudo cp nixos-updater /usr/local/bin/
```

## Usage

Basic usage:
```bash
nixos-updater
```

With options:
```bash
# Custom config file
nixos-updater -config ~/.config/nixos-updater/config.json

# Different log level
nixos-updater -log-level debug

# Disable rollback
nixos-updater -no-rollback

# Dry run (show what would be done)
nixos-updater -dry-run
```

## Configuration

Default configuration is automatically created at `~/.config/nixos-updater/config.json`:

```json
{
  "system_flake_path": "/etc/nixos",
  "home_flake_path": "/home/username/nixos",
  "state_dir": "/home/username/.nixos-update-state",
  "max_retries": 5,
  "log_level": "info",
  "enable_rollback": true
}
```

## Operations Performed

1. **Update system flake inputs** (if `/etc/nixos/flake.nix` exists)
2. **Update home flake inputs** (if `~/nixos/flake.nix` exists)  
3. **Rebuild NixOS system** (`sudo nixos-rebuild switch`) - **only if changes detected**
4. **Rebuild Home Manager** (`home-manager switch`) - **only if changes detected**

### Smart Change Detection

The updater compares flake.lock files before and after updates to determine if rebuilds are necessary:
- ✅ **Rebuilds are skipped** when no changes are detected in flake inputs
- 🔄 **Rebuilds proceed** only when flake.lock files have changed
- 📊 **Clear feedback** shows which operations were skipped vs executed

## Project Structure

```
├── cmd/nixos-updater/     # Main binary
├── pkg/
│   ├── config/            # Configuration management
│   ├── updater/           # Core update operations
│   ├── ui/                # ARTTUI terminal interface
│   ├── logger/            # Logging system
│   └── rollback/          # Rollback functionality
└── internal/
    ├── retry/             # Retry logic
    └── state/             # State management
```

## Testing

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## Requirements

- NixOS with flakes enabled
- Go 1.19+ (for building)
- `sudo` access for system operations
- `home-manager` installed (for home configuration rebuilds)

## Advantages over Bash Script

- ✅ **No hanging on errors** - Proper error handling without interactive prompts
- ✅ **Better process management** - Proper timeout and subprocess handling  
- ✅ **Structured logging** - JSON logs with timestamps and levels
- ✅ **Built-in JSON support** - No external `jq` dependency
- ✅ **Single binary** - Easy distribution and execution
- ✅ **Unit tested** - Reliable functionality with test coverage
- ✅ **Clean progress tracking** - Beautiful terminal UI with progress bars
- ✅ **Configurable** - JSON configuration vs hardcoded paths