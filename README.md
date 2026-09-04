# NetSnap

NetSnap is a native Go CLI tool that discovers devices on a local network, saves timestamped JSON snapshots, generates Markdown reports, compares snapshots over time, and continuously monitors networks with live alerting.

## Requirements

- Go 1.21+ (for building from source)
- `nmap` installed on the system (for network scanning)
- `libnotify` / `notify-send` (optional, for desktop pop-up alerts)

## Build & Install

```bash
# Clone and enter directory
cd Netsnap

# Build with Make
make build

# Or build directly with Go
go build -o bin/netsnap ./cmd/netsnap
```

The compiled binary will be placed at `bin/netsnap`. You can move it to your PATH (e.g. `/usr/local/bin/netsnap`).

## Usage

```bash
# Scan default auto-detected local subnet
./bin/netsnap scan

# Scan a specific subnet
./bin/netsnap scan --subnet 192.168.1.0/24

# Live watch & alert mode (periodically re-scans, diffs, and alerts)
./bin/netsnap watch --interval 30s
./bin/netsnap watch --notify terminal,desktop
./bin/netsnap watch --threshold 3 --interval 1m

# View Markdown report of the latest snapshot
./bin/netsnap report

# View Markdown report of a specific snapshot
./bin/netsnap report snapshot_2026-05-15_08-31-29.json

# List all available snapshots
./bin/netsnap list

# Compare two snapshots and display differences
./bin/netsnap diff snapshot_2026-05-15_08-27-26.json snapshot_2026-05-15_08-31-29.json
```

### Watch / Monitor Mode

The `netsnap watch` command (alias `netsnap monitor`) continuously monitors your network for drift:
- **Flapping Protection**: Configurable confirmation threshold (`--threshold 2`) prevents alert storms from dropped packets or sleeping devices.
- **Alert Dispatchers**: Supports colorized ANSI terminal output, Linux desktop notifications (`notify-send`), or both.
- **Graceful Shutdown**: Pressing `Ctrl+C` sends `SIGTERM` to any running scan processes, cleanly reaps child processes, and exits immediately.
- **TUI Ready**: The underlying monitor engine exposes strongly-typed discrete events over a Go channel (`<-chan monitor.Event`), designed for direct integration with Bubbletea.

### Global Flags

- `-d, --dir string`: Custom directory for storing snapshots and markdown reports (default: `"snapshots"`).
- `-h, --help`: Display help and command usage.

## Architecture

- **`cmd/netsnap`**: Application entrypoint and signal handling (`context.Context`).
- **`internal/cli`**: Cobra subcommand routing (`scan`, `watch`, `report`, `list`, `diff`).
- **`internal/monitor`**: Periodic scanning loop, flapping protection, and discrete event streaming.
- **`internal/scanner`**: Nmap XML parser and scanning engine with graceful SIGTERM termination.
- **`internal/differ`**: Snapshot comparison logic and text formatting.
- **`internal/reporter`**: Markdown generation and JSON persistence.
- **`internal/netutil`**: Native Go network interface detection and `net/netip` sorting.
- **`internal/model`**: Domain structures for snapshots, hosts, ports, and diffs.

## Notes

- Scanning without root still works, but OS detection (`-O`) requires root privileges.
- Snapshot JSON and Markdown files are saved to `snapshots/` (or custom `--dir`).
- First seen timestamps are automatically tracked across historical snapshots.
