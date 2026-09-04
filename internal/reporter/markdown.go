package reporter

import (
	"fmt"
	"strings"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
)

// GenerateMarkdown generates a Markdown report from a Snapshot struct,
// matching the exact structure and formatting of the legacy Python reporter.
func GenerateMarkdown(snapshot *model.Snapshot) string {
	if snapshot == nil {
		return ""
	}

	hosts := make([]model.Host, len(snapshot.Hosts))
	copy(hosts, snapshot.Hosts)
	netutil.SortHostsByIP(hosts)

	displayTimestamp := strings.Replace(snapshot.Timestamp, "T", " ", 1)

	subnet := snapshot.Subnet
	if subnet == "" {
		subnet = "unknown"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Network snapshot - %s\n", displayTimestamp))
	sb.WriteString(fmt.Sprintf("**Subnet:** %s\n", subnet))
	sb.WriteString(fmt.Sprintf("**Hosts found:** %d\n\n", len(hosts)))

	for _, host := range hosts {
		hostname := host.Hostname
		if hostname == "" {
			hostname = "unknown"
		}

		latencyText := "unknown"
		if host.LatencyMS != nil {
			latencyText = fmt.Sprintf("%gms", *host.LatencyMS)
		}

		mac := host.MAC
		if mac == "" {
			mac = "unknown"
		}

		osGuess := host.OSGuess
		if osGuess == "" {
			osGuess = "unknown"
		}

		sb.WriteString(fmt.Sprintf("## %s - %s\n", host.IP, hostname))
		sb.WriteString(fmt.Sprintf("- **MAC:** %s\n", mac))
		sb.WriteString(fmt.Sprintf("- **OS:** %s\n", osGuess))
		sb.WriteString(fmt.Sprintf("- **Latency:** %s\n", latencyText))

		if len(host.OpenPorts) > 0 {
			sb.WriteString("- **Open Ports:**\n")
			for _, port := range host.OpenPorts {
				service := port.Service
				if service == "" {
					service = "unknown"
				}
				state := port.State
				if state == "" {
					state = "unknown"
				}
				sb.WriteString(fmt.Sprintf("  - %d/tcp - %s - %s\n", port.Port, service, state))
			}
		} else {
			sb.WriteString("- **Open Ports:** none\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
