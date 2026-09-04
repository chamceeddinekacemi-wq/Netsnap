package netutil

import (
	"encoding/json"
	"os"

	"netsnap/internal/model"
)

// CollectFirstSeenMap iterates through all existing snapshot files in chronological order
// and maps each host IP to the timestamp it was first discovered.
func CollectFirstSeenMap(dir string) (map[string]string, error) {
	firstSeen := make(map[string]string)
	files, err := ListSnapshotFiles(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue // Skip unreadable file to match Python behavior
		}

		var snap model.Snapshot
		if err := json.Unmarshal(data, &snap); err != nil {
			continue // Skip corrupted JSON file
		}

		for _, host := range snap.Hosts {
			if host.IP == "" {
				continue
			}

			seenAt := host.FirstSeen
			if seenAt == "" {
				seenAt = snap.Timestamp
			}

			if seenAt != "" {
				if _, exists := firstSeen[host.IP]; !exists {
					firstSeen[host.IP] = seenAt
				}
			}
		}
	}

	return firstSeen, nil
}
