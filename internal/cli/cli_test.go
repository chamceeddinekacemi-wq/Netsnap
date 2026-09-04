package cli_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"netsnap/internal/cli"
)

func TestRootHelp(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("help command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "scan") || !strings.Contains(output, "diff") || !strings.Contains(output, "list") || !strings.Contains(output, "watch") {
		t.Errorf("expected subcommands in help output, got:\n%s", output)
	}
}

func TestListCommand(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	snapshotsDir := filepath.Join("..", "..", "snapshots")
	cmd.SetArgs([]string{"--dir", snapshotsDir, "list"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("list command failed: %v", err)
	}
}

func TestDiffCommand(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	snapshotsDir := filepath.Join("..", "..", "snapshots")
	cmd.SetArgs([]string{
		"--dir", snapshotsDir,
		"diff",
		"snapshot_2026-05-15_08-27-26.json",
		"snapshot_2026-05-15_08-31-29.json",
	})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("diff command failed: %v", err)
	}
}
