package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"netsnap/internal/netutil"
	"netsnap/internal/reporter"
)

func newReportCmd(cfg *Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report [snapshot_file]",
		Short: "Display the Markdown report of the latest or specified snapshot",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := netutil.EnsureSnapshotDir(cfg.SnapshotDir); err != nil {
				return err
			}

			var targetPath string
			if len(args) == 1 {
				targetPath = netutil.ResolveSnapshotPath(cfg.SnapshotDir, args[0])
			} else {
				latest, err := netutil.GetLatestSnapshotPath(cfg.SnapshotDir)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error: no snapshots found.")
					return err
				}
				targetPath = latest
			}

			if _, err := os.Stat(targetPath); err != nil {
				fmt.Fprintf(os.Stderr, "Snapshot not found: %s\n", targetPath)
				return err
			}

			snap, err := reporter.LoadSnapshot(targetPath)
			if err != nil {
				return fmt.Errorf("load snapshot: %w", err)
			}

			fmt.Print(reporter.GenerateMarkdown(snap))
			return nil
		},
	}

	return cmd
}
