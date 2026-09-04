package differ_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"netsnap/internal/differ"
	"netsnap/internal/model"
)

func loadTestSnapshot(t *testing.T, filename string) *model.Snapshot {
	t.Helper()
	path := filepath.Join("..", "..", "snapshots", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read test snapshot %s: %v", path, err)
	}

	var snap model.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("failed to unmarshal test snapshot %s: %v", path, err)
	}
	return &snap
}

func TestDifferAgainstRealSnapshots(t *testing.T) {
	snap1 := loadTestSnapshot(t, "snapshot_2026-05-15_08-27-26.json")
	snap2 := loadTestSnapshot(t, "snapshot_2026-05-15_08-31-29.json")

	diffResult := differ.Compare(snap1, snap2)
	formatted := differ.FormatDiff(diffResult)

	expectedSubstring := "[~] CHANGED: 172.16.0.1 (router)\n    Hostname: unknown -> router"
	if !strings.Contains(formatted, expectedSubstring) {
		t.Errorf("expected output to contain %q, got:\n%s", expectedSubstring, formatted)
	}

	if len(diffResult.Changed) != 4 {
		t.Errorf("expected 4 changed hosts, got %d", len(diffResult.Changed))
	}
	if len(diffResult.New) != 0 {
		t.Errorf("expected 0 new hosts, got %d", len(diffResult.New))
	}
	if len(diffResult.Gone) != 0 {
		t.Errorf("expected 0 gone hosts, got %d", len(diffResult.Gone))
	}
}

func TestDifferWithNewAndGoneHosts(t *testing.T) {
	snap1 := loadTestSnapshot(t, "snapshot_2026-05-14_21-40-50.json")
	snap2 := loadTestSnapshot(t, "snapshot_2026-05-15_08-27-26.json")

	diffResult := differ.Compare(snap1, snap2)
	formatted := differ.FormatDiff(diffResult)

	if len(diffResult.New) != 5 {
		t.Errorf("expected 5 new hosts, got %d", len(diffResult.New))
	}
	if len(diffResult.Gone) != 1 {
		t.Errorf("expected 1 gone host, got %d", len(diffResult.Gone))
	}

	if !strings.Contains(formatted, "[-] GONE HOST: 172.17.0.1 (void)") {
		t.Errorf("expected gone host 172.17.0.1 in output:\n%s", formatted)
	}
}
