package netutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	// ErrNoSnapshots is returned when an operation requires a snapshot but none are found.
	ErrNoSnapshots = errors.New("no snapshots found")
)

// CurrentTimestamp returns the current local time in ISO-8601 format without microseconds.
func CurrentTimestamp() string {
	return time.Now().Truncate(time.Second).Format("2006-01-02T15:04:05")
}

// EnsureSnapshotDir creates the target directory if it does not exist.
func EnsureSnapshotDir(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create snapshot directory %q: %w", dir, err)
	}
	return nil
}

// SnapshotStem converts an ISO timestamp string into a snapshot file stem.
// Example: "2026-05-15T08:31:29" -> "snapshot_2026-05-15_08-31-29"
func SnapshotStem(timestamp string) (string, error) {
	// Try parsing standard ISO formats
	layouts := []string{
		"2006-01-02T15:04:05",
		time.RFC3339,
		"2006-01-02 15:04:05",
	}

	var parsed time.Time
	var parseErr error
	for _, layout := range layouts {
		parsed, parseErr = time.Parse(layout, timestamp)
		if parseErr == nil {
			break
		}
	}

	if parseErr != nil {
		return "", fmt.Errorf("parse timestamp %q: %w", timestamp, parseErr)
	}

	return "snapshot_" + parsed.Format("2006-01-02_15-04-05"), nil
}

// BuildSnapshotPaths returns the paths to the JSON and Markdown files for a given timestamp.
func BuildSnapshotPaths(dir, timestamp string) (jsonPath, mdPath string, err error) {
	stem, err := SnapshotStem(timestamp)
	if err != nil {
		return "", "", err
	}
	jsonPath = filepath.Join(dir, stem+".json")
	mdPath = filepath.Join(dir, stem+".md")
	return jsonPath, mdPath, nil
}

// ListSnapshotFiles returns a sorted slice of all snapshot_*.json file paths within the directory.
func ListSnapshotFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read directory %q: %w", dir, err)
	}

	var snapshots []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "snapshot_") && strings.HasSuffix(name, ".json") {
			snapshots = append(snapshots, filepath.Join(dir, name))
		}
	}

	sort.Strings(snapshots)
	return snapshots, nil
}

// GetLatestSnapshotPath returns the path to the most recent snapshot JSON file.
func GetLatestSnapshotPath(dir string) (string, error) {
	files, err := ListSnapshotFiles(dir)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", ErrNoSnapshots
	}
	return files[len(files)-1], nil
}

// ResolveSnapshotPath resolves a user-provided snapshot path. If the path is absolute
// or exists in the current working directory, it is returned directly; otherwise,
// it is resolved relative to the configured snapshot directory.
func ResolveSnapshotPath(dir, pth string) string {
	if filepath.IsAbs(pth) {
		return pth
	}
	if _, err := os.Stat(pth); err == nil {
		return pth
	}
	return filepath.Join(dir, pth)
}
