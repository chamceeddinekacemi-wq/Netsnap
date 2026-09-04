package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"netsnap/internal/netutil"
)

func newListCmd(cfg *Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all existing snapshot files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := netutil.EnsureSnapshotDir(cfg.SnapshotDir); err != nil {
				return err
			}

			files, err := netutil.ListSnapshotFiles(cfg.SnapshotDir)
			if err != nil {
				return err
			}

			if len(files) == 0 {
				fmt.Fprintln(os.Stderr, "No snapshots found.")
				return netutil.ErrNoSnapshots
			}

			for _, f := range files {
				fmt.Println(f)
			}

			return nil
		},
	}

	return cmd
}
