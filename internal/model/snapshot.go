package model

// Port represents a discovered open network port and its associated service.
type Port struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
	State   string `json:"state"`
}

// Host represents a discovered host on the network.
type Host struct {
	IP        string   `json:"ip"`
	MAC       string   `json:"mac"`
	Hostname  string   `json:"hostname"`
	OSGuess   string   `json:"os_guess"`
	LatencyMS *float64 `json:"latency_ms"`
	OpenPorts []Port   `json:"open_ports"`
	FirstSeen string   `json:"first_seen"`
}

// Snapshot represents a full network scan snapshot at a given point in time.
type Snapshot struct {
	Timestamp string `json:"timestamp"`
	Subnet    string `json:"subnet"`
	Hosts     []Host `json:"hosts"`
}
