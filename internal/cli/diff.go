package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"netsnap/internal/differ"
	"netsnap/internal/netutil"
	"netsnap/internal/reporter"
)

func newDiffCmd(cfg *Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff <snapshot1> <snapshot2>",
		Short: "Compare two snapshots and display differences",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := netutil.EnsureSnapshotDir(cfg.SnapshotDir); err != nil {
				return err
			}

			path1 := netutil.ResolveSnapshotPath(cfg.SnapshotDir, args[0])
			path2 := netutil.ResolveSnapshotPath(cfg.SnapshotDir, args[1])

			if _, err := os.Stat(path1); err != nil {
				fmt.Fprintf(os.Stderr, "Snapshot not found: %s\n", args[0])
				return err
			}

			if _, err := os.Stat(path2); err != nil {
				fmt.Fprintf(os.Stderr, "Snapshot not found: %s\n", args[1])
				return err
			}

			snap1, err := reporter.LoadSnapshot(path1)
			if err != nil {
				return fmt.Errorf("failed to load %s: %w", path1, err)
			}

			snap2, err := reporter.LoadSnapshot(path2)
			if err != nil {
				return fmt.Errorf("failed to load %s: %w", path2, err)
			}

			diffResult := differ.Compare(snap1, snap2)
			formatted := differ.FormatDiff(diffResult)
			fmt.Println(formatted)

			return nil
		},
	}

	return cmd
}
