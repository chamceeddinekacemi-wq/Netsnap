package monitor

import (
	"context"
	"errors"
	"sync"
	"time"
)

// AlertSeverity defines the urgency of an alert.
type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeverityWarning  AlertSeverity = "warning"
	SeverityCritical AlertSeverity = "critical"
)

// Alert represents an aggregated notification message containing one or more events.
type Alert struct {
	Timestamp time.Time
	Title     string
	Message   string
	Severity  AlertSeverity
	Events    []Event
}

// Notifier defines the interface for dispatching alerts.
type Notifier interface {
	Send(ctx context.Context, alert Alert) error
}

// MultiNotifier dispatches alerts concurrently to multiple registered Notifiers.
type MultiNotifier struct {
	notifiers []Notifier
}

// NewMultiNotifier creates a MultiNotifier with the given notifiers.
func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{notifiers: notifiers}
}

// Send concurrently delivers the alert to all registered notifiers.
func (m *MultiNotifier) Send(ctx context.Context, alert Alert) error {
	if len(m.notifiers) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(m.notifiers))

	for _, n := range m.notifiers {
		wg.Add(1)
		go func(notifier Notifier) {
			defer wg.Done()
			if err := notifier.Send(ctx, alert); err != nil {
				errCh <- err
			}
		}(n)
	}

	wg.Wait()
	close(errCh)

	var errList []error
	for err := range errCh {
		errList = append(errList, err)
	}

	if len(errList) > 0 {
		return errors.Join(errList...)
	}

	return nil
}
