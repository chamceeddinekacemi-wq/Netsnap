package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
	"netsnap/internal/reporter"
	"netsnap/internal/scanner"
)

func newScanCmd(cfg *Config) *cobra.Command {
	var subnet string

	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan a network subnet and save a timestamped snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := netutil.EnsureSnapshotDir(cfg.SnapshotDir); err != nil {
				return err
			}

			firstSeen, err := netutil.CollectFirstSeenMap(cfg.SnapshotDir)
			if err != nil {
				firstSeen = make(map[string]string)
			}

			targetSubnet := subnet
			if targetSubnet == "" {
				targetSubnet = netutil.GetLocalSubnet()
			}

			timestamp := netutil.CurrentTimestamp()

			if warning := scanner.RootWarning(); warning != "" {
				fmt.Println(warning)
			}

			fmt.Println("scanning...")

			nmapScanner := scanner.NewNmapScanner()
			hosts, err := nmapScanner.Scan(cmd.Context(), targetSubnet, firstSeen, timestamp)
			if err != nil {
				return fmt.Errorf("scan failed: %w", err)
			}

			snap := &model.Snapshot{
				Timestamp: timestamp,
				Subnet:    targetSubnet,
				Hosts:     hosts,
			}

			jsonPath, mdPath, err := reporter.WriteSnapshotReports(cfg.SnapshotDir, snap)
			if err != nil {
				return fmt.Errorf("failed to write snapshot reports: %w", err)
			}

			fmt.Printf("[+] Found %d hosts\n", len(hosts))
			fmt.Printf("[*] Snapshot saved: %s\n", jsonPath)
			fmt.Printf("[*] Report saved: %s\n", mdPath)
			fmt.Println("[OK] Done.")

			return nil
		},
	}

	cmd.Flags().StringVar(&subnet, "subnet", "", "Override target subnet for scanning (e.g. 192.168.1.0/24)")

	return cmd
}
