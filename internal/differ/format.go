package differ

import (
	"fmt"
	"sort"
	"strings"

	"netsnap/internal/model"
)

func hostLabel(h model.Host) string {
	ip := h.IP
	if ip == "" {
		ip = "unknown"
	}
	return fmt.Sprintf("%s (%s)", ip, h.Hostname)
}

func portSummary(h model.Host) string {
	sortedPorts := make([]model.Port, len(h.OpenPorts))
	copy(sortedPorts, h.OpenPorts)
	sort.Slice(sortedPorts, func(i, j int) bool {
		return sortedPorts[i].Port < sortedPorts[j].Port
	})

	parts := make([]string, len(sortedPorts))
	for i, p := range sortedPorts {
		service := p.Service
		if service == "" {
			service = "unknown"
		}
		parts[i] = fmt.Sprintf("%d/%s", p.Port, service)
	}
	return strings.Join(parts, ", ")
}

// FormatDiff formats a DiffResult into human-readable terminal output.
func FormatDiff(diff *model.DiffResult) string {
	if diff == nil {
		return "No differences found."
	}

	var blocks []string

	for _, host := range diff.New {
		lines := []string{fmt.Sprintf("[+] NEW HOST: %s", hostLabel(host))}
		if len(host.OpenPorts) > 0 {
			lines = append(lines, fmt.Sprintf("    Ports: %s", portSummary(host)))
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}

	for _, host := range diff.Gone {
		blocks = append(blocks, fmt.Sprintf("[-] GONE HOST: %s", hostLabel(host)))
	}

	for _, item := range diff.Changed {
		lines := []string{fmt.Sprintf("[~] CHANGED: %s", hostLabel(item.Host))}
		for _, change := range item.Changes {
			lines = append(lines, fmt.Sprintf("    %s", change))
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}

	if len(blocks) == 0 {
		return "No differences found."
	}

	return strings.Join(blocks, "\n\n")
}
