from datetime import datetime
from pathlib import Path
from Utils import ensure_snapshot_dir,ip_sort_key
import json

def _snapshot_stem(timestamp):
    return "snapshot_" + datetime.fromisoformat(timestamp).strftime("%Y-%m-%d_%H-%M-%S")

def build_snapshot_paths(t):
    stem = _snapshot_stem(t)
    snapshot_dir = ensure_snapshot_dir()
    return (snapshot_dir / f"{stem}.json", snapshot_dir / f"{stem}.md")

def save_json_report(snapshot): #snapshot is dict
    json_path, md_path = build_snapshot_paths(snapshot["timestamp"])

    with json_path.open("w",encoding="utf-8") as handle:
        json.dump(snapshot,handle,indent=2)
        # indent=2 makes the JSON file human-readable with nice formatting.
    return json_path

def generate_markdown(snapshot): #snapshot is dict
    hosts = sorted(snapshot.get("hosts",[]),key = lambda item: ip_sort_key(item["ip"]))
    timestamp = snapshot["timestamp"].replace("T"," ")
    lines = [
        f"# Network snapshot - {timestamp}",
        f"**Subnet:** {snapshot.get('subnet','unknown')}",
        f"**Hosts found:** {len(hosts)}",
        "",
    ]
    for host in hosts:
        hostname =  host.get("hostname") or "unknown" 
        latency = host.get("latency_ms")
        latency_text = f"{latency}ms" if latency is not None else "unknown"
        lines.extend([
            f"## {host['ip']} - {hostname}",
            f"- **MAC:** {host.get('mac') or 'unknown'}",
            f"- **OS:** {host.get('os_guess') or 'unknown'}",
            f"- **Latency:** {latency_text}",
        ])
        ports = host.get("open_ports")
        if ports:
            lines.extend([
                    f"- **Open Ports:**"
                ])
            for port in ports:
                lines.extend([
                    f"  - {port.get('port')}/tcp - {port.get('service', 'unknown')} - {port.get('state')}"
                ])
        else:
            lines.extend([
                f"- **Open Ports:** none"
            ])
        lines.extend([""])
    return "\n".join(lines)

def save_markdown_report(snap):
    json_path, md_path = build_snapshot_paths(snap["timestamp"])
    with md_path.open("w",encoding="utf-8") as handle:
        handle.write(generate_markdown(snap))
    return md_path

def write_snapshot_reports(snap):
    json_path = save_json_report(snap)
    md_path = save_markdown_report(snap)
    return json_path, md_path