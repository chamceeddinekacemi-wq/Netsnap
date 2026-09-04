package model_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"netsnap/internal/model"
)

func TestSnapshotUnmarshaling(t *testing.T) {
	snapshotsDir := filepath.Join("..", "..", "snapshots")
	files, err := os.ReadDir(snapshotsDir)
	if err != nil {
		t.Fatalf("failed to read snapshots directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}

		t.Run(file.Name(), func(t *testing.T) {
			path := filepath.Join(snapshotsDir, file.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read %s: %v", path, err)
			}

			var snap model.Snapshot
			if err := json.Unmarshal(data, &snap); err != nil {
				t.Fatalf("failed to unmarshal %s: %v", path, err)
			}

			if snap.Timestamp == "" {
				t.Errorf("%s: timestamp is empty", file.Name())
			}
		})
	}
}
