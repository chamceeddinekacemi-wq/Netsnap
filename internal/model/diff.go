package model

// HostDiff represents a host that has experienced modifications between two snapshots.
type HostDiff struct {
	Host    Host     `json:"host"`
	Changes []string `json:"changes"`
}

// DiffResult represents the categorized differences between two network snapshots.
type DiffResult struct {
	New     []Host     `json:"new"`
	Gone    []Host     `json:"gone"`
	Changed []HostDiff `json:"changed"`
}
