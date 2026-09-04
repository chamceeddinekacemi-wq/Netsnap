# NetSnap

NetSnap is a native Go CLI tool that discovers devices on a local network, saves timestamped JSON snapshots, generates Markdown reports, and compares snapshots over time to detect network drift.

## Requirements

- Go 1.21+ (for building from source)
- `nmap` installed on the system (for network scanning)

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

# View Markdown report of the latest snapshot
./bin/netsnap report

# View Markdown report of a specific snapshot
./bin/netsnap report snapshot_2026-05-15_08-31-29.json

# List all available snapshots
./bin/netsnap list

# Compare two snapshots and display differences
./bin/netsnap diff snapshot_2026-05-15_08-27-26.json snapshot_2026-05-15_08-31-29.json
```

### Global Flags

- `-d, --dir string`: Custom directory for storing snapshots and markdown reports (default: `"snapshots"`).
- `-h, --help`: Display help and command usage.

## Architecture

- **`cmd/netsnap`**: Application entrypoint and signal handling (`context.Context`).
- **`internal/cli`**: Cobra subcommand routing (`scan`, `report`, `list`, `diff`).
- **`internal/scanner`**: Nmap XML parser and scanning engine.
- **`internal/differ`**: Snapshot comparison logic and text formatting.
- **`internal/reporter`**: Markdown generation and JSON persistence.
- **`internal/netutil`**: Native Go network interface detection and `net/netip` sorting.
- **`internal/model`**: Domain structures for snapshots, hosts, ports, and diffs.

## Notes

- Scanning without root still works, but OS detection (`-O`) requires root privileges.
- Snapshot JSON and Markdown files are saved to `snapshots/` (or custom `--dir`).
- First seen timestamps are automatically tracked across historical snapshots.
