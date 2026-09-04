package cli

import (
	"github.com/spf13/cobra"
)

// Config holds global CLI configuration options.
type Config struct {
	SnapshotDir string
}

// NewRootCmd initializes the root command and attaches all subcommands.
func NewRootCmd() *cobra.Command {
	cfg := &Config{}

	rootCmd := &cobra.Command{
		Use:   "netsnap",
		Short: "NetSnap is a network scanner, snapshot manager, and diffing tool",
		Long: `NetSnap discovers hosts on local networks, saves timestamped JSON snapshots,
generates Markdown reports, and tracks network drift over time with diffs.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().StringVarP(
		&cfg.SnapshotDir,
		"dir",
		"d",
		"snapshots",
		"Directory for storing snapshots and markdown reports",
	)

	rootCmd.AddCommand(
		newScanCmd(cfg),
		newReportCmd(cfg),
		newListCmd(cfg),
		newDiffCmd(cfg),
		newWatchCmd(cfg),
	)

	return rootCmd
}
