package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"netsnap/internal/monitor"
	"netsnap/internal/netutil"
	"netsnap/internal/scanner"
)

func newWatchCmd(cfg *Config) *cobra.Command {
	var (
		subnetFlag        string
		intervalFlag      time.Duration
		notifyFlag        []string
		saveOnChangeFlag  bool
		seedLatestFlag    bool
		missThresholdFlag int
	)

	cmd := &cobra.Command{
		Use:     "watch",
		Aliases: []string{"monitor"},
		Short:   "Continuously monitor a subnet and alert on network changes",
		Long: `Periodically re-scans the target subnet, diffs against the baseline,
and dispatches live alerts via terminal output and/or desktop notifications
when hosts appear, disappear, or change ports/services. Includes flapping protection.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if warning := scanner.RootWarning(); warning != "" {
				fmt.Fprintln(os.Stderr, warning)
			}

			targetSubnet := subnetFlag
			if targetSubnet == "" {
				targetSubnet = netutil.GetLocalSubnet()
			}

			// Configure notifiers based on --notify flag
			var notifiers []monitor.Notifier
			var activeNotifiers []string

			wantTerminal := false
			wantDesktop := false

			for _, n := range notifyFlag {
				for _, part := range strings.Split(n, ",") {
					switch strings.TrimSpace(strings.ToLower(part)) {
					case "terminal":
						wantTerminal = true
					case "desktop":
						wantDesktop = true
					case "all":
						wantTerminal = true
						wantDesktop = true
					}
				}
			}

			if wantTerminal || (!wantTerminal && !wantDesktop) {
				notifiers = append(notifiers, monitor.NewTerminalNotifier(os.Stdout))
				activeNotifiers = append(activeNotifiers, "terminal")
			}

			if wantDesktop {
				dn, err := monitor.NewDesktopNotifier()
				if err != nil {
					fmt.Fprintf(os.Stderr, "[!] Desktop notifications unavailable: %v\n", err)
				} else {
					notifiers = append(notifiers, dn)
					activeNotifiers = append(activeNotifiers, "desktop")
				}
			}

			multiNotifier := monitor.NewMultiNotifier(notifiers...)

			engineCfg := monitor.EngineConfig{
				Subnet:        targetSubnet,
				Interval:      intervalFlag,
				SnapshotDir:   cfg.SnapshotDir,
				SaveOnChange:  saveOnChangeFlag,
				SeedLatest:    seedLatestFlag,
				MissThreshold: missThresholdFlag,
				Notifier:      multiNotifier,
			}

			engine := monitor.NewEngine(engineCfg)

			fmt.Printf("[*] NetSnap Watch active on subnet %s (interval: %v, threshold: %d scans)\n",
				targetSubnet, intervalFlag, missThresholdFlag)
			fmt.Printf("[*] Notifications: [%s] | Press Ctrl+C to stop.\n\n",
				strings.Join(activeNotifiers, ", "))

			err := engine.Run(cmd.Context())
			if err != nil && cmd.Context().Err() != nil {
				fmt.Println("\n[!] Monitoring stopped.")
				return nil
			}

			return err
		},
	}

	cmd.Flags().StringVar(&subnetFlag, "subnet", "", "Override target subnet (e.g. 192.168.1.0/24)")
	cmd.Flags().DurationVarP(&intervalFlag, "interval", "i", 30*time.Second, "Scan interval (e.g. 15s, 1m, 5m)")
	cmd.Flags().StringSliceVar(&notifyFlag, "notify", []string{"terminal"}, "Alert channels: terminal, desktop, or all")
	cmd.Flags().BoolVar(&saveOnChangeFlag, "save-on-change", true, "Save new snapshot when changes are detected")
	cmd.Flags().BoolVar(&seedLatestFlag, "seed-latest", true, "Seed baseline with most recent snapshot")
	cmd.Flags().IntVar(&missThresholdFlag, "threshold", 2, "Consecutive missed scans before alerting offline (flapping protection)")

	return cmd
}
