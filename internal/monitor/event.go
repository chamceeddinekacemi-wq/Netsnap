package monitor

import (
	"fmt"
	"time"

	"netsnap/internal/model"
)

// Event is the marker interface implemented by all monitor events.
type Event interface {
	EventTime() time.Time
	EventName() string
}

// ScanStartedEvent is emitted when a new scanning cycle begins.
type ScanStartedEvent struct {
	Time   time.Time
	Subnet string
	Cycle  int
}

func (e ScanStartedEvent) EventTime() time.Time { return e.Time }
func (e ScanStartedEvent) EventName() string    { return "SCAN_STARTED" }

// ScanCompletedEvent is emitted when a scanning cycle completes.
type ScanCompletedEvent struct {
	Time      time.Time
	Subnet    string
	Cycle     int
	HostCount int
	Duration  time.Duration
}

func (e ScanCompletedEvent) EventTime() time.Time { return e.Time }
func (e ScanCompletedEvent) EventName() string    { return "SCAN_COMPLETED" }

// HostAppearedEvent is emitted when a new host appears on the network.
type HostAppearedEvent struct {
	Time time.Time
	Host model.Host
}

func (e HostAppearedEvent) EventTime() time.Time { return e.Time }
func (e HostAppearedEvent) EventName() string    { return "HOST_APPEARED" }

// HostDisappearedEvent is emitted when a host goes offline after reaching the miss threshold.
type HostDisappearedEvent struct {
	Time time.Time
	Host model.Host
}

func (e HostDisappearedEvent) EventTime() time.Time { return e.Time }
func (e HostDisappearedEvent) EventName() string    { return "HOST_DISAPPEARED" }

// HostModifiedEvent is emitted when host metadata (hostname, MAC, OS) changes.
type HostModifiedEvent struct {
	Time    time.Time
	Host    model.Host
	Changes []string
}

func (e HostModifiedEvent) EventTime() time.Time { return e.Time }
func (e HostModifiedEvent) EventName() string    { return "HOST_MODIFIED" }

// PortOpenedEvent is emitted when a port transitions to open on a host.
type PortOpenedEvent struct {
	Time time.Time
	Host model.Host
	Port model.Port
}

func (e PortOpenedEvent) EventTime() time.Time { return e.Time }
func (e PortOpenedEvent) EventName() string    { return "PORT_OPENED" }

// PortClosedEvent is emitted when an open port closes.
type PortClosedEvent struct {
	Time time.Time
	Host model.Host
	Port model.Port
}

func (e PortClosedEvent) EventTime() time.Time { return e.Time }
func (e PortClosedEvent) EventName() string    { return "PORT_CLOSED" }

// ErrorEvent is emitted when an error occurs during monitoring.
type ErrorEvent struct {
	Time time.Time
	Err  error
}

func (e ErrorEvent) EventTime() time.Time { return e.Time }
func (e ErrorEvent) EventName() string    { return "ERROR" }
func (e ErrorEvent) Error() string        { return fmt.Sprintf("[%s] %v", e.Time.Format(time.RFC3339), e.Err) }
