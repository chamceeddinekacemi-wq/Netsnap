package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
)

// LoadSnapshot reads a JSON snapshot file from the specified path and unmarshals it.
func LoadSnapshot(path string) (*model.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read snapshot %q: %w", path, err)
	}

	var snap model.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot %q: %w", path, err)
	}

	return &snap, nil
}

// SaveJSONReport writes the snapshot to a formatted JSON file.
func SaveJSONReport(dir string, snapshot *model.Snapshot) (string, error) {
	if err := netutil.EnsureSnapshotDir(dir); err != nil {
		return "", err
	}

	jsonPath, _, err := netutil.BuildSnapshotPaths(dir, snapshot.Timestamp)
	if err != nil {
		return "", err
	}

	// 2-space indentation matching Python json.dump(..., indent=2)
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal snapshot: %w", err)
	}

	// Append trailing newline to be POSIX compliant
	data = append(data, '\n')

	if err := os.WriteFile(jsonPath, data, 0644); err != nil {
		return "", fmt.Errorf("write JSON snapshot %q: %w", jsonPath, err)
	}

	return jsonPath, nil
}

// SaveMarkdownReport generates and writes the snapshot to a Markdown report file.
func SaveMarkdownReport(dir string, snapshot *model.Snapshot) (string, error) {
	if err := netutil.EnsureSnapshotDir(dir); err != nil {
		return "", err
	}

	_, mdPath, err := netutil.BuildSnapshotPaths(dir, snapshot.Timestamp)
	if err != nil {
		return "", err
	}

	mdContent := GenerateMarkdown(snapshot)
	if err := os.WriteFile(mdPath, []byte(mdContent), 0644); err != nil {
		return "", fmt.Errorf("write Markdown report %q: %w", mdPath, err)
	}

	return mdPath, nil
}

// WriteSnapshotReports saves both the JSON and Markdown report files for a snapshot.
func WriteSnapshotReports(dir string, snapshot *model.Snapshot) (jsonPath string, mdPath string, err error) {
	jsonPath, err = SaveJSONReport(dir, snapshot)
	if err != nil {
		return "", "", err
	}

	mdPath, err = SaveMarkdownReport(dir, snapshot)
	if err != nil {
		return "", "", err
	}

	return jsonPath, mdPath, nil
}
