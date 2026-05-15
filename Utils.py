from datetime import datetime
from pathlib import Path
import json
import subprocess
import socket
import ipaddress
#------paths----------#
curdir = Path(__file__).resolve().parent
snapdir = curdir / "snapshots"

# this gives you the current time
def current_timestamp():
    return datetime.now().replace(microsecond=0).isoformat()


def ip_sort_key(ip_address):
    parts = []
    for chunk in ip_address.split("."):
        parts.append(int(chunk) if chunk.isdigit() else 999)
    return tuple(parts)

def ensure_snapshot_dir():
    snapdir.mkdir(parents=True,exist_ok=True)
    return snapdir

def list_snapshot_files():
    return sorted(snapdir.glob("snapshot_*.json"))

def load_snapshot(path):
    with open(path,"r") as file:
        return json.load(file)
    
def get_latest_snapshot_path():
    snaps = list_snapshot_files()
    return None if not snaps else snaps[-1]

def resolve_snapshot_path(pth):
    p = Path(pth)
    if p.is_absolute() or p.exists():
        return p
    return snapdir / p

def _parse_route_output(output):
    tokens = output.split()
    device = tokens[tokens.index("dev") + 1] if "dev" in tokens else None
    source = tokens[tokens.index("src") + 1] if "src" in tokens else None
    return device, source

def derive_subnet_from_ip(ip_address):
    octets = ip_address.split(".")
    if len(octets) != 4:
        return f"{ip_address}/24"
    return ".".join(octets[:3] + ["0"]) + "/24"
def get_local_ip():
    route = subprocess.run(
        ["ip", "route", "get", "1.1.1.1"],
        capture_output=True, text=True, check=False
    )
    if route.returncode == 0:
        _device, source = _parse_route_output(route.stdout.strip())
        if source:
            return source
    # socket fallback
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    try:
        sock.connect(("8.8.8.8", 80))
        return sock.getsockname()[0]
    except OSError:
        return "127.0.0.1"
    finally:
        sock.close()

def get_local_subnet():
    route = subprocess.run(
        ["ip", "route", "get", "1.1.1.1"],
        capture_output=True, text=True, check=False
    )
    if route.returncode == 0:
        device, source = _parse_route_output(route.stdout.strip())
        if device and source:
            addr = subprocess.run(
                ["ip", "-o", "-f", "inet", "addr", "show", "dev", device],
                capture_output=True, text=True, check=False
            )
            for line in addr.stdout.splitlines():
                for token in line.split():
                    if token.startswith(source + "/"):
                        return ipaddress.ip_interface(token).network.with_prefixlen
    return derive_subnet_from_ip(get_local_ip())

def collect_first_seen_map():
    first_seen = {}
    for path in list_snapshot_files():
        try:
            snapshot = load_snapshot(path)
        except (json.JSONDecodeError, OSError):
            continue
        for host in snapshot.get("hosts", []):
            ip = host.get("ip")
            seen_at = host.get("first_seen") or snapshot.get("timestamp")
            if ip and seen_at and ip not in first_seen:
                first_seen[ip] = seen_at
    return first_seen
