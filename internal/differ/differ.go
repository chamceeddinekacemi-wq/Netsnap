package differ

import (
	"fmt"
	"sort"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
)

// Compare analyzes two snapshots and identifies new, gone, and modified hosts.
func Compare(oldSnap, newSnap *model.Snapshot) *model.DiffResult {
	oldMap := make(map[string]model.Host)
	if oldSnap != nil {
		for _, h := range oldSnap.Hosts {
			if h.IP != "" {
				oldMap[h.IP] = h
			}
		}
	}

	newMap := make(map[string]model.Host)
	if newSnap != nil {
		for _, h := range newSnap.Hosts {
			if h.IP != "" {
				newMap[h.IP] = h
			}
		}
	}

	var newIPs, goneIPs, commonIPs []string

	for ip := range newMap {
		if _, exists := oldMap[ip]; !exists {
			newIPs = append(newIPs, ip)
		} else {
			commonIPs = append(commonIPs, ip)
		}
	}

	for ip := range oldMap {
		if _, exists := newMap[ip]; !exists {
			goneIPs = append(goneIPs, ip)
		}
	}

	// Sort IPs numerically
	sortIPs(newIPs)
	sortIPs(goneIPs)
	sortIPs(commonIPs)

	result := &model.DiffResult{
		New:     make([]model.Host, 0, len(newIPs)),
		Gone:    make([]model.Host, 0, len(goneIPs)),
		Changed: make([]model.HostDiff, 0),
	}

	for _, ip := range newIPs {
		result.New = append(result.New, newMap[ip])
	}

	for _, ip := range goneIPs {
		result.Gone = append(result.Gone, oldMap[ip])
	}

	for _, ip := range commonIPs {
		oldHost := oldMap[ip]
		newHost := newMap[ip]
		changes := hostChanges(oldHost, newHost)
		if len(changes) > 0 {
			result.Changed = append(result.Changed, model.HostDiff{
				Host:    newHost,
				Changes: changes,
			})
		}
	}

	return result
}

func sortIPs(ips []string) {
	sort.Slice(ips, func(i, j int) bool {
		return netutil.CompareIPs(ips[i], ips[j]) < 0
	})
}

func orUnknown(val string) string {
	if val == "" {
		return "unknown"
	}
	return val
}

func hostChanges(oldHost, newHost model.Host) []string {
	var changes []string

	fields := []struct {
		label  string
		oldVal string
		newVal string
	}{
		{"Hostname", oldHost.Hostname, newHost.Hostname},
		{"MAC", oldHost.MAC, newHost.MAC},
		{"OS", oldHost.OSGuess, newHost.OSGuess},
	}

	for _, f := range fields {
		if f.oldVal != f.newVal {
			changes = append(changes, fmt.Sprintf("%s: %s -> %s", f.label, orUnknown(f.oldVal), orUnknown(f.newVal)))
		}
	}

	oldPorts := make(map[int]model.Port)
	for _, p := range oldHost.OpenPorts {
		oldPorts[p.Port] = p
	}

	newPorts := make(map[int]model.Port)
	for _, p := range newHost.OpenPorts {
		newPorts[p.Port] = p
	}

	var openedPortNums, closedPortNums, commonPortNums []int

	for portNum := range newPorts {
		if _, exists := oldPorts[portNum]; !exists {
			openedPortNums = append(openedPortNums, portNum)
		} else {
			commonPortNums = append(commonPortNums, portNum)
		}
	}

	for portNum := range oldPorts {
		if _, exists := newPorts[portNum]; !exists {
			closedPortNums = append(closedPortNums, portNum)
		}
	}

	sort.Ints(openedPortNums)
	sort.Ints(closedPortNums)
	sort.Ints(commonPortNums)

	for _, p := range openedPortNums {
		port := newPorts[p]
		service := orUnknown(port.Service)
		changes = append(changes, fmt.Sprintf("Port %d/%s - OPENED", p, service))
	}

	for _, p := range closedPortNums {
		port := oldPorts[p]
		service := orUnknown(port.Service)
		changes = append(changes, fmt.Sprintf("Port %d/%s - CLOSED", p, service))
	}

	for _, p := range commonPortNums {
		oldP := oldPorts[p]
		newP := newPorts[p]
		if oldP.Service != newP.Service {
			changes = append(changes, fmt.Sprintf(
				"Port %d service: %s -> %s",
				p,
				orUnknown(oldP.Service),
				orUnknown(newP.Service),
			))
		}
	}

	return changes
}
