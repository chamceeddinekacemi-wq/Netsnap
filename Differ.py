from Utils import ip_sort_key

def _host_map(snapshot):
    host_map = {}
    hosts = snapshot.get("hosts",[])
    for host in hosts:
        if host.get("ip"): #only hosts that have un ip
            host_map[host['ip']] = host
    return host_map

def _port_map(host):
    port_map = {}
    ports = host.get("open_ports",[])
    for port in ports:
        port_map[int(port["port"])] = port
    return port_map

def _host_changes(old_host, new_host):
    changes = []
    new_ports = _port_map(new_host)
    old_ports = _port_map(old_host)
    for field, label in (("hostname","Hostname"), ("mac","MAC"), ("os_guess", "OS")):
        if old_host.get(field,"") != new_host.get(field,""):
            changes.append(f"{label}: {old_host.get(field) or 'unknown'} -> {new_host.get(field) or 'unknown'}")
    for port in sorted(new_ports.keys() - old_ports.keys()):
        changes.append(f"Port {port}/{new_ports[port].get('service','unknown')} - OPENED")
    for port in sorted(old_ports.keys() - new_ports.keys()):
        changes.append(f"Port {port}/{old_ports[port].get('service','unknown')} - CLOSED")
    for port in sorted(old_ports.keys() & new_ports.keys()):
        if old_ports[port].get("service","") != new_ports[port].get("service",""):
            changes.append(
                f"Port {port} service: {old_ports[port].get('service') or 'unknown'} "
                f"-> {new_ports[port].get('service') or 'unknown'}"
            )
    return changes

def compare_snapshots(old_snapshot,new_snapshot):
    # it returns a dict with 3 keys
    # {
    # "new": [...],      # hosts that appeared
    # "gone": [...],     # hosts that disappeared  
    # "changed": [...],  # hosts that changed
    # }
    compartion = {}
    old_h = _host_map(old_snapshot)
    new_h = _host_map(new_snapshot)
    old_ips = set(old_h)
    new_ips = set(new_h)
    compartion["new"] = [new_h[ip] for ip in sorted(new_ips - old_ips, key=ip_sort_key)]
    
    compartion["gone"] = [old_h[ip] for ip in sorted(old_ips - new_ips, key=ip_sort_key)]
    changed = []
    for ip in sorted(old_ips & new_ips, key=ip_sort_key):
       changes = _host_changes(old_h[ip], new_h[ip])  # compare one host at a time
       if changes:
            changed.append({"host": new_h[ip], "changes": changes})
    compartion["changed"] = changed
    return compartion

def _host_label(host):
    hostname = host.get("hostname","unknown")
    return f"{host.get('ip','unknown')} ({hostname})"

def _port_summary(host):
    line = ""
    ports = sorted(host.get('open_ports',[]), key=lambda item: int(item['port']))
    parts = []
    for port in ports:
        parts.append(f"{port['port']}/{port.get('service', 'unknown')}")

    return ", ".join(parts)
 
def format_diff(diff_result):
    blocks = []

    for host in diff_result["new"]:
        lines = [f"[+] NEW HOST: {_host_label(host)}"]
        if host.get("open_ports"):
            lines.append(f"    Ports: {_port_summary(host)}")
        blocks.append("\n".join(lines))

    for host in diff_result["gone"]:
        blocks.append(f"[-] GONE HOST: {_host_label(host)}")

    for item in diff_result["changed"]:
        lines = [f"[~] CHANGED: {_host_label(item['host'])}"]
        lines.extend(f"    {change}" for change in item["changes"])
        blocks.append("\n".join(lines))

    return "\n\n".join(blocks) if blocks else "No differences found."
    
                      