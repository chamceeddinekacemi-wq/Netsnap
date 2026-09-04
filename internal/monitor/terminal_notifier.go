package monitor

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

// TerminalNotifier writes colorized alert messages to an io.Writer (default os.Stdout).
type TerminalNotifier struct {
	out io.Writer
	mu  sync.Mutex
}

// NewTerminalNotifier creates a new TerminalNotifier writing to out.
func NewTerminalNotifier(out io.Writer) *TerminalNotifier {
	if out == nil {
		out = os.Stdout
	}
	return &TerminalNotifier{out: out}
}

// Send formats and prints the alert to the configured output stream.
func (t *TerminalNotifier) Send(ctx context.Context, alert Alert) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	timeStr := alert.Timestamp.Format("15:04:05")

	var prefixColor string
	switch alert.Severity {
	case SeverityCritical:
		prefixColor = colorRed + colorBold
	case SeverityWarning:
		prefixColor = colorYellow + colorBold
	default:
		prefixColor = colorCyan
	}

	fmt.Fprintf(t.out, "\n%s[%s] %s%s\n", prefixColor, timeStr, alert.Title, colorReset)
	if alert.Message != "" {
		fmt.Fprintln(t.out, alert.Message)
	}

	return nil
}
