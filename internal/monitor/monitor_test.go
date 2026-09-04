package monitor_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"netsnap/internal/model"
	"netsnap/internal/monitor"
)

// MockScanner allows simulating dynamic network scans across cycles.
type MockScanner struct {
	mu     sync.Mutex
	scans  [][]model.Host
	cursor int
}

func (m *MockScanner) Scan(ctx context.Context, subnet string, firstSeen map[string]string, seenAt string) ([]model.Host, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if m.cursor >= len(m.scans) {
		if len(m.scans) > 0 {
			return m.scans[len(m.scans)-1], nil
		}
		return nil, nil
	}

	hosts := m.scans[m.cursor]
	m.cursor++
	return hosts, nil
}

// MockNotifier captures alerts in-memory for assertion.
type MockNotifier struct {
	mu     sync.Mutex
	alerts []monitor.Alert
}

func (m *MockNotifier) Send(ctx context.Context, alert monitor.Alert) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alerts = append(m.alerts, alert)
	return nil
}

func (m *MockNotifier) Alerts() []monitor.Alert {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := make([]monitor.Alert, len(m.alerts))
	copy(copied, m.alerts)
	return copied
}

func TestEngine_NewHostDetection(t *testing.T) {
	mockScan := &MockScanner{
		scans: [][]model.Host{
			// Cycle 1: Baseline
			{
				{IP: "192.168.1.1", Hostname: "router"},
			},
			// Cycle 2: New host appears
			{
				{IP: "192.168.1.1", Hostname: "router"},
				{IP: "192.168.1.50", Hostname: "laptop", OpenPorts: []model.Port{{Port: 22, Service: "ssh", State: "open"}}},
			},
		},
	}

	notifier := &MockNotifier{}
	cfg := monitor.EngineConfig{
		Subnet:        "192.168.1.0/24",
		Interval:      10 * time.Millisecond,
		SnapshotDir:   t.TempDir(),
		MissThreshold: 2,
		Scanner:       mockScan,
		Notifier:      notifier,
	}

	engine := monitor.NewEngine(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	var receivedEvents []monitor.Event
	doneCh := make(chan struct{})

	go func() {
		defer close(doneCh)
		for ev := range engine.Events() {
			receivedEvents = append(receivedEvents, ev)
		}
	}()

	_ = engine.Run(ctx)
	<-doneCh

	var hostAppearedCount int
	var portOpenedCount int

	for _, ev := range receivedEvents {
		switch e := ev.(type) {
		case monitor.HostAppearedEvent:
			hostAppearedCount++
			if e.Host.IP != "192.168.1.50" {
				t.Errorf("unexpected host IP appeared: %s", e.Host.IP)
			}
		case monitor.PortOpenedEvent:
			portOpenedCount++
			if e.Port.Port != 22 {
				t.Errorf("unexpected port opened: %d", e.Port.Port)
			}
		}
	}

	if hostAppearedCount != 1 {
		t.Errorf("expected 1 HostAppearedEvent, got %d", hostAppearedCount)
	}
	if portOpenedCount != 1 {
		t.Errorf("expected 1 PortOpenedEvent, got %d", portOpenedCount)
	}
	if len(notifier.Alerts()) == 0 {
		t.Errorf("expected at least 1 alert sent to notifier")
	}
}

func TestEngine_FlappingProtection(t *testing.T) {
	// Scenario: Host drops momentarily in scan 2, then recovers in scan 3.
	// With MissThreshold = 2, NO disappeared or re-appeared event should fire!
	mockScan := &MockScanner{
		scans: [][]model.Host{
			// Cycle 1: Baseline
			{
				{IP: "192.168.1.1", Hostname: "router"},
				{IP: "192.168.1.100", Hostname: "flaky-device"},
			},
			// Cycle 2: Momentarily dropped
			{
				{IP: "192.168.1.1", Hostname: "router"},
			},
			// Cycle 3: Recovered
			{
				{IP: "192.168.1.1", Hostname: "router"},
				{IP: "192.168.1.100", Hostname: "flaky-device"},
			},
		},
	}

	notifier := &MockNotifier{}
	cfg := monitor.EngineConfig{
		Subnet:        "192.168.1.0/24",
		Interval:      10 * time.Millisecond,
		SnapshotDir:   t.TempDir(),
		MissThreshold: 2,
		Scanner:       mockScan,
		Notifier:      notifier,
	}

	engine := monitor.NewEngine(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	var disappearedCount int
	var appearedCount int
	doneCh := make(chan struct{})

	go func() {
		defer close(doneCh)
		for ev := range engine.Events() {
			switch ev.(type) {
			case monitor.HostDisappearedEvent:
				disappearedCount++
			case monitor.HostAppearedEvent:
				appearedCount++
			}
		}
	}()

	_ = engine.Run(ctx)
	<-doneCh

	if disappearedCount != 0 {
		t.Errorf("flapping protection failed: expected 0 disappeared events, got %d", disappearedCount)
	}
	if appearedCount != 0 {
		t.Errorf("flapping protection failed: expected 0 appeared events on recovery, got %d", appearedCount)
	}
}

func TestEngine_ConfirmedDisappearance(t *testing.T) {
	// Scenario: Host drops for 2 consecutive cycles.
	// With MissThreshold = 2, HostDisappearedEvent SHOULD fire on the 2nd miss.
	mockScan := &MockScanner{
		scans: [][]model.Host{
			// Cycle 1: Baseline
			{
				{IP: "192.168.1.1", Hostname: "router"},
				{IP: "192.168.1.200", Hostname: "offline-host"},
			},
			// Cycle 2: First miss
			{
				{IP: "192.168.1.1", Hostname: "router"},
			},
			// Cycle 3: Second miss
			{
				{IP: "192.168.1.1", Hostname: "router"},
			},
		},
	}

	notifier := &MockNotifier{}
	cfg := monitor.EngineConfig{
		Subnet:        "192.168.1.0/24",
		Interval:      10 * time.Millisecond,
		SnapshotDir:   t.TempDir(),
		MissThreshold: 2,
		Scanner:       mockScan,
		Notifier:      notifier,
	}

	engine := monitor.NewEngine(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	var disappearedCount int
	doneCh := make(chan struct{})

	go func() {
		defer close(doneCh)
		for ev := range engine.Events() {
			if _, ok := ev.(monitor.HostDisappearedEvent); ok {
				disappearedCount++
			}
		}
	}()

	_ = engine.Run(ctx)
	<-doneCh

	if disappearedCount != 1 {
		t.Errorf("expected 1 HostDisappearedEvent after 2 consecutive misses, got %d", disappearedCount)
	}
}
