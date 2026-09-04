package monitor

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"netsnap/internal/differ"
	"netsnap/internal/model"
	"netsnap/internal/netutil"
	"netsnap/internal/reporter"
	"netsnap/internal/scanner"
)

// EngineConfig configures the monitor engine.
type EngineConfig struct {
	Subnet           string
	Interval         time.Duration
	SnapshotDir      string
	SaveOnChange     bool
	SeedLatest       bool
	MissThreshold    int
	DebounceCooldown time.Duration
	Scanner          scanner.Scanner
	Notifier         Notifier
}

// Engine orchestrates periodic network scanning, change detection, and alert dispatching.
type Engine struct {
	cfg          EngineConfig
	baseline     *model.Snapshot
	missCounts   map[string]int
	recentAlerts map[string]time.Time
	firstSeen    map[string]string
	cycle        int
	events       chan Event
	mu           sync.RWMutex
}

// NewEngine creates a new monitor Engine with the given configuration.
func NewEngine(cfg EngineConfig) *Engine {
	if cfg.Interval <= 0 {
		cfg.Interval = 30 * time.Second
	}
	if cfg.MissThreshold <= 0 {
		cfg.MissThreshold = 2
	}
	if cfg.SnapshotDir == "" {
		cfg.SnapshotDir = "snapshots"
	}
	if cfg.Scanner == nil {
		cfg.Scanner = scanner.NewNmapScanner()
	}
	if cfg.Notifier == nil {
		cfg.Notifier = NewTerminalNotifier(nil)
	}

	return &Engine{
		cfg:          cfg,
		missCounts:   make(map[string]int),
		recentAlerts: make(map[string]time.Time),
		firstSeen:    make(map[string]string),
		events:       make(chan Event, 128),
	}
}

// Events returns a read-only channel of strongly-typed monitor events.
// A future Bubbletea TUI can consume this channel directly as tea.Msg events.
func (e *Engine) Events() <-chan Event {
	return e.events
}

func (e *Engine) emit(event Event) {
	select {
	case e.events <- event:
	default:
		// Drop event if buffer full to prevent engine deadlock
	}
}

// Run executes the monitoring loop until ctx is cancelled.
func (e *Engine) Run(ctx context.Context) error {
	defer close(e.events)

	if err := netutil.EnsureSnapshotDir(e.cfg.SnapshotDir); err != nil {
		return err
	}

	// Load historical first seen map
	if firstSeen, err := netutil.CollectFirstSeenMap(e.cfg.SnapshotDir); err == nil {
		e.firstSeen = firstSeen
	}

	// Seed baseline with latest snapshot if requested
	if e.cfg.SeedLatest {
		if latestPath, err := netutil.GetLatestSnapshotPath(e.cfg.SnapshotDir); err == nil && latestPath != "" {
			if snap, err := reporter.LoadSnapshot(latestPath); err == nil {
				e.mu.Lock()
				e.baseline = snap
				e.mu.Unlock()
			}
		}
	}

	// Execute initial scan cycle
	if err := e.executeCycle(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		e.emit(ErrorEvent{Time: time.Now(), Err: err})
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(e.cfg.Interval):
			if err := e.executeCycle(ctx); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				e.emit(ErrorEvent{Time: time.Now(), Err: err})
			}
		}
	}
}

func (e *Engine) executeCycle(ctx context.Context) error {
	e.cycle++
	cycleNum := e.cycle

	subnet := e.cfg.Subnet
	if subnet == "" {
		subnet = netutil.GetLocalSubnet()
	}

	startTime := time.Now()
	timestamp := netutil.CurrentTimestamp()

	e.emit(ScanStartedEvent{
		Time:   startTime,
		Subnet: subnet,
		Cycle:  cycleNum,
	})

	hosts, err := e.cfg.Scanner.Scan(ctx, subnet, e.firstSeen, timestamp)
	if err != nil {
		return err
	}

	duration := time.Since(startTime)

	e.emit(ScanCompletedEvent{
		Time:      time.Now(),
		Subnet:    subnet,
		Cycle:     cycleNum,
		HostCount: len(hosts),
		Duration:  duration,
	})

	// Update first seen map in-memory
	for _, h := range hosts {
		if _, exists := e.firstSeen[h.IP]; !exists {
			e.firstSeen[h.IP] = h.FirstSeen
		}
	}

	currentSnap := &model.Snapshot{
		Timestamp: timestamp,
		Subnet:    subnet,
		Hosts:     hosts,
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// If no baseline exists (e.g. first scan without seed), establish baseline without alerting
	if e.baseline == nil {
		e.baseline = currentSnap
		return nil
	}

	// Process changes and handle flapping protection
	events, alert := e.processChanges(currentSnap)

	for _, ev := range events {
		e.emit(ev)
	}

	if alert != nil {
		_ = e.cfg.Notifier.Send(ctx, *alert)

		if e.cfg.SaveOnChange {
			_, _, _ = reporter.WriteSnapshotReports(e.cfg.SnapshotDir, currentSnap)
		}
	}

	// Update baseline to the current snapshot
	e.baseline = currentSnap

	return nil
}

func (e *Engine) processChanges(currentSnap *model.Snapshot) ([]Event, *Alert) {
	currentHostMap := make(map[string]model.Host)
	for _, h := range currentSnap.Hosts {
		if h.IP != "" {
			currentHostMap[h.IP] = h
		}
	}

	baselineHostMap := make(map[string]model.Host)
	for _, h := range e.baseline.Hosts {
		if h.IP != "" {
			baselineHostMap[h.IP] = h
		}
	}

	var events []Event
	var alertLines []string
	now := time.Now()

	// 1. Check for New Hosts
	for ip, host := range currentHostMap {
		if _, existed := baselineHostMap[ip]; !existed {
			// If it was in miss counts (tentatively gone from an earlier cycle), recover silently
			if e.missCounts[ip] > 0 {
				e.missCounts[ip] = 0
				continue
			}

			// Genuinely new host
			e.missCounts[ip] = 0
			events = append(events, HostAppearedEvent{Time: now, Host: host})
			alertLines = append(alertLines, fmt.Sprintf("[+] NEW HOST: %s (%s)", host.IP, host.Hostname))

			for _, p := range host.OpenPorts {
				events = append(events, PortOpenedEvent{Time: now, Host: host, Port: p})
			}
		} else {
			// Host was in baseline and is in current scan: reset any pending miss count
			e.missCounts[ip] = 0
		}
	}

	// 2. Check for Missing Hosts (with Flapping Protection)
	for ip, oldHost := range baselineHostMap {
		if _, stillPresent := currentHostMap[ip]; !stillPresent {
			e.missCounts[ip]++
			if e.missCounts[ip] >= e.cfg.MissThreshold {
				// Reached consecutive miss threshold: declare gone
				events = append(events, HostDisappearedEvent{Time: now, Host: oldHost})
				alertLines = append(alertLines, fmt.Sprintf("[-] GONE HOST: %s (%s)", oldHost.IP, oldHost.Hostname))
				delete(e.missCounts, ip)
			} else {
				// Preserve host in current baseline to prevent premature alert flapping
				currentHostMap[ip] = oldHost
			}
		}
	}

	// 3. Check for Modified Hosts & Port Changes
	diffResult := differ.Compare(e.baseline, currentSnap)
	for _, changed := range diffResult.Changed {
		events = append(events, HostModifiedEvent{
			Time:    now,
			Host:    changed.Host,
			Changes: changed.Changes,
		})

		alertLines = append(alertLines, fmt.Sprintf("[~] CHANGED: %s (%s)", changed.Host.IP, changed.Host.Hostname))
		for _, c := range changed.Changes {
			alertLines = append(alertLines, fmt.Sprintf("    %s", c))
		}
	}

	// Rebuild currentSnap.Hosts to include tentative hosts retained by flapping protection
	retainedHosts := make([]model.Host, 0, len(currentHostMap))
	for _, h := range currentHostMap {
		retainedHosts = append(retainedHosts, h)
	}
	netutil.SortHostsByIP(retainedHosts)
	currentSnap.Hosts = retainedHosts

	if len(events) == 0 {
		return nil, nil
	}

	severity := SeverityInfo
	if len(diffResult.Changed) > 0 {
		severity = SeverityWarning
	}
	for _, ev := range events {
		if _, ok := ev.(HostDisappearedEvent); ok {
			severity = SeverityWarning
		}
	}

	alert := &Alert{
		Timestamp: now,
		Title:     fmt.Sprintf("Network Alert (%d changes detected)", len(alertLines)),
		Message:   strings.Join(alertLines, "\n"),
		Severity:  severity,
		Events:    events,
	}

	return events, alert
}
