package reporter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"netsnap/internal/reporter"
)

func TestGenerateMarkdownAgainstRealSnapshot(t *testing.T) {
	jsonPath := filepath.Join("..", "..", "snapshots", "snapshot_2026-05-15_08-31-29.json")
	mdPath := filepath.Join("..", "..", "snapshots", "snapshot_2026-05-15_08-31-29.md")

	snap, err := reporter.LoadSnapshot(jsonPath)
	if err != nil {
		t.Fatalf("LoadSnapshot failed: %v", err)
	}

	generatedMD := reporter.GenerateMarkdown(snap)

	expectedMDBytes, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("failed to read expected markdown: %v", err)
	}

	expectedMD := string(expectedMDBytes)

	// Normalize CRLF to LF just in case
	generatedClean := strings.TrimSpace(strings.ReplaceAll(generatedMD, "\r\n", "\n"))
	expectedClean := strings.TrimSpace(strings.ReplaceAll(expectedMD, "\r\n", "\n"))

	if generatedClean != expectedClean {
		t.Errorf("generated markdown does not match expected.\nGot:\n%s\n\nWant:\n%s", generatedClean, expectedClean)
	}
}

func TestWriteSnapshotReportsTempDir(t *testing.T) {
	tempDir := t.TempDir()
	jsonPath := filepath.Join("..", "..", "snapshots", "snapshot_2026-05-15_08-31-29.json")

	snap, err := reporter.LoadSnapshot(jsonPath)
	if err != nil {
		t.Fatalf("LoadSnapshot failed: %v", err)
	}

	savedJSON, savedMD, err := reporter.WriteSnapshotReports(tempDir, snap)
	if err != nil {
		t.Fatalf("WriteSnapshotReports failed: %v", err)
	}

	if _, err := os.Stat(savedJSON); err != nil {
		t.Errorf("saved JSON file missing: %v", err)
	}
	if _, err := os.Stat(savedMD); err != nil {
		t.Errorf("saved MD file missing: %v", err)
	}
}
