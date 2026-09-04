package scanner_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"netsnap/internal/scanner"
)

const sampleNmapXML = `<?xml version="1.0" encoding="UTF-8"?>
<nmaprun scanner="nmap" version="7.92">
<host>
	<status state="up"/>
	<address addr="172.16.0.1" addrtype="ipv4"/>
	<address addr="aa:c1:ab:32:16:8c" addrtype="mac"/>
	<hostnames>
		<hostname name="router" type="PTR"/>
	</hostnames>
	<ports>
		<port protocol="tcp" portid="80">
			<state state="open"/>
			<service name="http"/>
		</port>
		<port protocol="tcp" portid="22">
			<state state="closed"/>
			<service name="ssh"/>
		</port>
	</ports>
	<os>
		<osmatch name="Linux 3.1" accuracy="95"/>
	</os>
	<times srtt="1234"/>
</host>
<host>
	<status state="down"/>
	<address addr="172.16.0.99" addrtype="ipv4"/>
</host>
</nmaprun>`

func TestParseNmapXML(t *testing.T) {
	firstSeenMap := map[string]string{
		"172.16.0.1": "2026-05-10T12:00:00",
	}
	seenAt := "2026-05-15T08:30:00"

	hosts, err := scanner.ParseNmapXML(strings.NewReader(sampleNmapXML), firstSeenMap, seenAt)
	if err != nil {
		t.Fatalf("ParseNmapXML failed: %v", err)
	}

	if len(hosts) != 1 {
		t.Fatalf("expected 1 up host, got %d", len(hosts))
	}

	h := hosts[0]
	if h.IP != "172.16.0.1" {
		t.Errorf("expected IP 172.16.0.1, got %s", h.IP)
	}
	if h.MAC != "AA:C1:AB:32:16:8C" {
		t.Errorf("expected MAC AA:C1:AB:32:16:8C, got %s", h.MAC)
	}
	if h.Hostname != "router" {
		t.Errorf("expected hostname router, got %s", h.Hostname)
	}
	if h.OSGuess != "Linux 3.1" {
		t.Errorf("expected OS Linux 3.1, got %s", h.OSGuess)
	}
	if h.LatencyMS == nil || *h.LatencyMS != 1.23 {
		t.Errorf("expected latency 1.23ms, got %v", h.LatencyMS)
	}
	if len(h.OpenPorts) != 1 {
		t.Fatalf("expected 1 open port, got %d", len(h.OpenPorts))
	}
	if h.OpenPorts[0].Port != 80 || h.OpenPorts[0].Service != "http" {
		t.Errorf("unexpected port: %+v", h.OpenPorts[0])
	}
	if h.FirstSeen != "2026-05-10T12:00:00" {
		t.Errorf("expected first seen 2026-05-10T12:00:00, got %s", h.FirstSeen)
	}
}

func TestCheckNmapBinary(t *testing.T) {
	if err := scanner.CheckNmapBinary(); err != nil {
		t.Logf("nmap not installed on test host: %v", err)
	}
}

func TestParseNmapXML_Truncated(t *testing.T) {
	truncatedInputs := []string{
		"",
		"<?xml",
		"<?xml version=\"1.0\"?><nmaprun><host><status state=\"up\"/>",
		"<malformed",
	}

	for _, input := range truncatedInputs {
		t.Run("truncated input", func(t *testing.T) {
			_, err := scanner.ParseNmapXML(strings.NewReader(input), nil, "2026-01-01T00:00:00")
			if err == nil {
				t.Errorf("expected error on truncated XML, got nil")
			}
		})
	}
}

func TestScanContextCancellationDuringActiveScan(t *testing.T) {
	if err := scanner.CheckNmapBinary(); err != nil {
		t.Skip("nmap binary not available, skipping active scan test")
	}

	sc := scanner.NewNmapScanner()
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel context after a tiny delay while scan is active
	time.AfterFunc(15*time.Millisecond, cancel)

	_, err := sc.Scan(ctx, "127.0.0.1/32", nil, "2026-01-01T00:00:00")
	if err == nil {
		t.Fatalf("expected error on cancelled scan, got nil")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected error to wrap context.Canceled, got: %v", err)
	}
}
