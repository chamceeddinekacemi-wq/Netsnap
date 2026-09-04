package netutil_test

import (
	"path/filepath"
	"testing"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
)

func TestCompareIPs(t *testing.T) {
	tests := []struct {
		name     string
		ipA      string
		ipB      string
		expected int // -1 if A < B, 0 if equal, 1 if A > B
	}{
		{"less than", "192.168.1.2", "192.168.1.10", -1},
		{"greater than", "192.168.1.10", "192.168.1.2", 1},
		{"equal", "10.0.0.1", "10.0.0.1", 0},
		{"different subnets", "10.0.0.1", "172.16.0.1", -1},
		{"invalid fallback", "invalid.ip", "10.0.0.1", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := netutil.CompareIPs(tt.ipA, tt.ipB)
			if (tt.expected < 0 && res >= 0) || (tt.expected > 0 && res <= 0) || (tt.expected == 0 && res != 0) {
				t.Errorf("CompareIPs(%q, %q) = %d; expected sign %d", tt.ipA, tt.ipB, res, tt.expected)
			}
		})
	}
}

func TestSortHostsByIP(t *testing.T) {
	hosts := []model.Host{
		{IP: "192.168.1.254"},
		{IP: "192.168.1.2"},
		{IP: "192.168.1.15"},
		{IP: "10.0.0.1"},
	}

	netutil.SortHostsByIP(hosts)

	expectedOrder := []string{"10.0.0.1", "192.168.1.2", "192.168.1.15", "192.168.1.254"}
	for i, h := range hosts {
		if h.IP != expectedOrder[i] {
			t.Errorf("index %d: got %s, want %s", i, h.IP, expectedOrder[i])
		}
	}
}

func TestDeriveSubnetFromIP(t *testing.T) {
	tests := []struct {
		ip       string
		expected string
	}{
		{"192.168.1.42", "192.168.1.0/24"},
		{"10.20.30.40", "10.20.30.0/24"},
		{"invalid", "invalid/24"},
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			got := netutil.DeriveSubnetFromIP(tt.ip)
			if got != tt.expected {
				t.Errorf("DeriveSubnetFromIP(%q) = %q; want %q", tt.ip, got, tt.expected)
			}
		})
	}
}

func TestSnapshotStem(t *testing.T) {
	tests := []struct {
		timestamp string
		expected  string
		wantErr   bool
	}{
		{"2026-05-15T08:31:29", "snapshot_2026-05-15_08-31-29", false},
		{"2026-05-15 08:31:29", "snapshot_2026-05-15_08-31-29", false},
		{"invalid-time", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.timestamp, func(t *testing.T) {
			got, err := netutil.SnapshotStem(tt.timestamp)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error status: %v", err)
			}
			if got != tt.expected {
				t.Errorf("SnapshotStem(%q) = %q; want %q", tt.timestamp, got, tt.expected)
			}
		})
	}
}

func TestCollectFirstSeenMap(t *testing.T) {
	dir := filepath.Join("..", "..", "snapshots")
	firstSeen, err := netutil.CollectFirstSeenMap(dir)
	if err != nil {
		t.Fatalf("CollectFirstSeenMap failed: %v", err)
	}

	if len(firstSeen) == 0 {
		t.Errorf("expected non-empty first seen map for test snapshots directory")
	}

	// 172.16.0.1 is in the test snapshots
	if _, ok := firstSeen["172.16.0.1"]; !ok {
		t.Errorf("expected 172.16.0.1 in first seen map")
	}
}
