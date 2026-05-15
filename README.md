# NetSnap

NetSnap is a small Python CLI tool that discovers devices on a local network,
saves timestamped JSON snapshots, generates Markdown reports, and compares
snapshots over time.

## Requirements

- Python 3
- `nmap` installed on the system
- `python-nmap` installed in your Python environment

## Install

```bash
sudo apt update
sudo apt install nmap
python3 -m pip install python-nmap
```

## Usage

Run commands from inside the `netsnap/` directory:

```bash
python3 main.py --scan
python3 main.py --scan --subnet 10.0.0.0/24
python3 main.py --report
python3 main.py --list
python3 main.py --diff snapshot_2025-04-16_14-30-00.json snapshot_2025-04-17_09-00-00.json
```

You can also pass full paths to `--diff` if the files are outside `snapshots/`.

## Notes

- Scanning without root still works, but OS detection may be limited.
- Snapshot JSON and Markdown files are written to `snapshots/`.
- If the snapshot directory does not exist, NetSnap creates it automatically.
