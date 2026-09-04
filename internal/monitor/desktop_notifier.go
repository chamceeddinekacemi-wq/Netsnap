package monitor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// DesktopNotifier sends system desktop notifications using notify-send.
type DesktopNotifier struct {
	binaryPath string
	appName    string
}

// NewDesktopNotifier creates a new DesktopNotifier.
func NewDesktopNotifier() (*DesktopNotifier, error) {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return nil, fmt.Errorf("notify-send not available: %w", err)
	}
	return &DesktopNotifier{
		binaryPath: path,
		appName:    "NetSnap",
	}, nil
}

// IsDesktopAvailable checks whether a graphical display environment is active.
func IsDesktopAvailable() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// Send invokes notify-send with urgency and timeout settings.
func (d *DesktopNotifier) Send(ctx context.Context, alert Alert) error {
	if !IsDesktopAvailable() {
		// Headless environment; degrade gracefully
		return nil
	}

	urgency := "normal"
	switch alert.Severity {
	case SeverityCritical:
		urgency = "critical"
	case SeverityWarning:
		urgency = "normal"
	case SeverityInfo:
		urgency = "low"
	}

	args := []string{
		"-a", d.appName,
		"-u", urgency,
		"-t", "5000",
		alert.Title,
	}

	if alert.Message != "" {
		// Truncate message if too long for desktop notification
		msg := alert.Message
		if len(msg) > 300 {
			msg = msg[:297] + "..."
		}
		args = append(args, msg)
	}

	cmdCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, d.binaryPath, args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("notify-send failed: %w", err)
	}

	return nil
}
