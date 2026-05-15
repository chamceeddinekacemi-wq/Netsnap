import argparse
import sys
from Differ import compare_snapshots, format_diff
from Reporter import generate_markdown, write_snapshot_reports
from Scanner import root_warning, scan_subnet
from Utils import (
    collect_first_seen_map,
    current_timestamp,
    ensure_snapshot_dir,
    get_latest_snapshot_path,
    get_local_subnet,
    list_snapshot_files,
    load_snapshot,
    resolve_snapshot_path,
)
def print_stderr(message):
    print(message, file=sys.stderr)

def build_parser():
    parser = argparse.ArgumentParser(description="Capture and compare network snapshots.")
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--scan",action="store_true")
    group.add_argument("--report", action="store_true")
    group.add_argument("--list", action="store_true")
    group.add_argument("--diff", nargs=2,metavar=("SNAPSHOT1","SNAPSHOT2"))
    parser.add_argument("--subnet",help="override subnet for scans")
    return parser

def run_scan(subnet):
    _first_seen = collect_first_seen_map()
    selected_subnet = subnet or get_local_subnet()
    timestamp = current_timestamp()
    rw = root_warning()
    if rw:
        print(rw)
    print("scanning...")
    hosts = scan_subnet(selected_subnet,_first_seen,timestamp)
    snapshot = {
        "timestamp": timestamp,
        "subnet": selected_subnet,
        "hosts": hosts,
    }
    json_path, md_path = write_snapshot_reports(snapshot)
    print(f"[+] Found {len(hosts)} hosts")
    print(f"[*] Snapshot saved: {json_path}")
    print(f"[*] Report saved: {md_path}")
    print("[OK] Done.")

    return 0

def run_report():
    ensure_snapshot_dir()
    latest_snap_path = get_latest_snapshot_path()
    if not latest_snap_path:
        print("errur, no snapshots found!")
        return 1
    snapshot = load_snapshot(latest_snap_path)
    print(generate_markdown(snapshot))

    return 0 
        
def run_list():
    ensure_snapshot_dir()
    snapshot_list = list_snapshot_files()
    if snapshot_list:
        for snap in snapshot_list:
            print(snap)
        return 0
    else:
        print_stderr("No snapshots found.")
        return 1

def run_diff(paths):
    p1 = resolve_snapshot_path(paths[0])
    p2 = resolve_snapshot_path(paths[1])
    if not p1.exists():
        print_stderr(f"Snapshot not found: {paths[0]}")
        return 1
    if not p2.exists():
        print_stderr(f"Snapshot not found: {paths[1]}")
        return 1
    snap1 = load_snapshot(p1)
    snap2 = load_snapshot(p2)
    diff = compare_snapshots(snap1,snap2)
    formated_diff = format_diff(diff)
    print(formated_diff)
    return 0

def main():
    parser = build_parser()
    args = parser.parse_args()
    
    if args.subnet and not args.scan:
        parser.error("--subnet can only be used with --scan")
    
    try:
        if args.scan:
            return run_scan(args.subnet)
        if args.report:
            return run_report()
        if args.list:
            return run_list()
        if args.diff:
            return run_diff(args.diff)
    except RuntimeError as exc:
        print_stderr(str(exc))
        return 1
    except ValueError as exc:
        print_stderr(f"Invalid data: {exc}")
        return 1
    except OSError as exc:
        print_stderr(f"Unexpected OS error: {exc}")
        return 1

if __name__ == "__main__":
    sys.exit(main())