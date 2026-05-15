import os
import subprocess
import socket
from Utils import current_timestamp,ip_sort_key
def is_root():
    return hasattr(os, "geteuid") and os.geteuid() == 0

def root_warning():
    return None if is_root() else "Running without root. OS detection may be limited."

def check_nmap_binary():
    try:
        result = subprocess.run(["nmap","--version"],capture_output=True,text=True,check=False)
        return result.returncode == 0
    except FileNotFoundError:
        return False
    # capture_output=True → don't print output to terminal
    # text=True → output as string not bytes
    # check=False → don't crash if command fails

def _scan_arguments():
    args = ["-T4", "-sV", "--top-ports", "100"]
    if is_root():
        args.insert(1, "-O") 
        print("root is running..")
    return " ".join(args)

def _extract_hostname(host_data,ip_address):
    for item in host_data.get("hostnames", []):
        name = item.get("name")
        if name:
            return name
    try:
        return socket.gethostbyaddr(ip_address)[0]
    except(socket.herror,socket.gaierror,OSError):
        return ""
    
def _extract_os_guess(host_data):
    matches = host_data.get("osmatch",[])
    if matches:
        return matches[0].get("name","")
    return ""

def _extract_latency(host_data):
    srtt = host_data.get("times", {}).get("srtt")
    if srtt in (None, ""):
        return None
    try:
        return round(float(srtt) / 1000, 2)
    except (TypeError, ValueError):
        return None

def _extract_open_ports(host_data):
    ports = []
    for protocol in host_data.all_protocols():
        for port, details in sorted(host_data[protocol].items()):
            if details.get("state") == "open":
                port_details = {
                    "port": int(port),
                    "service": details.get("name", "unknown"),
                    "state": details.get("state", "unknown"),
                    }
                ports.append(port_details)
    return ports

def _build_host_record(host_data,host_key,first_seen_map,seen_at):
    
    if host_data.state() != "up":
        return None

    ip = host_data.get("addresses",{}).get("ipv4",host_key)
    mac = host_data.get("addresses",{}).get("mac","")
    hostname = _extract_hostname(host_data,ip)
    os_guess = _extract_os_guess(host_data)
    latency = _extract_latency(host_data)
    open_ports = _extract_open_ports(host_data)
    first_seen = first_seen_map.get(ip,seen_at)
    
    host_record = {
        "ip": ip,         # from host_data addresses
        "mac": mac,        # from host_data addresses
        "hostname": hostname,   # use _extract_hostname()
        "os_guess": os_guess,   # use _extract_os_guess()
        "latency_ms": latency, # use _extract_latency()
        "open_ports": open_ports, # use _extract_open_ports()
        "first_seen": first_seen, # from first_seen_map or seen_at
        }
    return host_record

def _get_nmap_module():
    try:
        import nmap
    except ImportError as exc:
        raise RuntimeError(
            "python-nmap not installed. Install with: pip install python-nmap"
        ) from exc
    return nmap

def scan_subnet(subnet,first_seen_map=None,seen_at=None):
    if not check_nmap_binary():
        raise RuntimeError("nmap not found. Install it!")
    nmap = _get_nmap_module()
    scanner = nmap.PortScanner()
    first_seen_map = first_seen_map or {}
    seen_at = seen_at or current_timestamp()
    
    try:
        scanner.scan(hosts=subnet,arguments=_scan_arguments())
    except nmap.PortScannerError as exc:
        raise RuntimeError(str(exc)) from exc

    hosts = []
    for host_key in scanner.all_hosts():
        try:
            record = _build_host_record(scanner[host_key],host_key,first_seen_map,seen_at)
        except (KeyError,TypeError,ValueError,OSError):
            continue
        if record:
            hosts.append(record)
    hosts.sort(key=lambda item: ip_sort_key(item["ip"]))
    return hosts
