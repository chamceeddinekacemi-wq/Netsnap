package scanner

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"netsnap/internal/model"
	"netsnap/internal/netutil"
)

// Scanner defines the contract for network scanning.
type Scanner interface {
	Scan(ctx context.Context, subnet string, firstSeenMap map[string]string, seenAt string) ([]model.Host, error)
}

// IsRoot checks whether the current process is running with root privileges.
func IsRoot() bool {
	return os.Geteuid() == 0
}

// RootWarning returns a cautionary warning if not running with root privileges.
func RootWarning() string {
	if IsRoot() {
		return ""
	}
	return "Running without root. OS detection may be limited."
}

// CheckNmapBinary verifies that the nmap binary is available on the PATH.
func CheckNmapBinary() error {
	_, err := exec.LookPath("nmap")
	if err != nil {
		return fmt.Errorf("nmap not found on system PATH: %w", err)
	}
	return nil
}

// NmapScanner implements Scanner by executing the system nmap binary and parsing XML output.
type NmapScanner struct {
	binaryPath string
}

// NewNmapScanner creates an instance of NmapScanner.
func NewNmapScanner() *NmapScanner {
	path, _ := exec.LookPath("nmap")
	if path == "" {
		path = "nmap"
	}
	return &NmapScanner{binaryPath: path}
}

// Nmap XML schema structures
type nmapRun struct {
	XMLName xml.Name   `xml:"nmaprun"`
	Hosts   []nmapHost `xml:"host"`
}

type nmapHost struct {
	Status    nmapStatus    `xml:"status"`
	Addresses []nmapAddress `xml:"address"`
	Hostnames nmapHostnames `xml:"hostnames"`
	Ports     nmapPorts     `xml:"ports"`
	OS        nmapOS        `xml:"os"`
	Times     nmapTimes     `xml:"times"`
}

type nmapStatus struct {
	State string `xml:"state,attr"`
}

type nmapAddress struct {
	Addr     string `xml:"addr,attr"`
	AddrType string `xml:"addrtype,attr"`
}

type nmapHostnames struct {
	Hostnames []nmapHostname `xml:"hostname"`
}

type nmapHostname struct {
	Name string `xml:"name,attr"`
}

type nmapPorts struct {
	Ports []nmapPort `xml:"port"`
}

type nmapPort struct {
	Protocol string      `xml:"protocol,attr"`
	PortID   int         `xml:"portid,attr"`
	State    nmapState   `xml:"state"`
	Service  nmapService `xml:"service"`
}

type nmapState struct {
	State string `xml:"state,attr"`
}

type nmapService struct {
	Name string `xml:"name,attr"`
}

type nmapOS struct {
	OSMatches []nmapOSMatch `xml:"osmatch"`
}

type nmapOSMatch struct {
	Name string `xml:"name,attr"`
}

type nmapTimes struct {
	SRTT string `xml:"srtt,attr"`
}

// ParseNmapXML unmarshals nmap XML output from an io.Reader and converts it to []model.Host.
func ParseNmapXML(r io.Reader, firstSeenMap map[string]string, seenAt string) ([]model.Host, error) {
	var run nmapRun
	decoder := xml.NewDecoder(r)
	if err := decoder.Decode(&run); err != nil {
		return nil, fmt.Errorf("decode nmap XML: %w", err)
	}

	var hosts []model.Host
	for _, nh := range run.Hosts {
		if nh.Status.State != "up" {
			continue
		}

		var ip, mac string
		for _, addr := range nh.Addresses {
			switch addr.AddrType {
			case "ipv4":
				ip = addr.Addr
			case "mac":
				mac = strings.ToUpper(addr.Addr)
			}
		}

		if ip == "" {
			continue
		}

		hostname := ""
		for _, h := range nh.Hostnames.Hostnames {
			if h.Name != "" {
				hostname = h.Name
				break
			}
		}

		if hostname == "" {
			// Reverse DNS fallback
			if names, err := net.LookupAddr(ip); err == nil && len(names) > 0 {
				hostname = strings.TrimSuffix(names[0], ".")
			}
		}

		osGuess := ""
		if len(nh.OS.OSMatches) > 0 {
			osGuess = nh.OS.OSMatches[0].Name
		}

		var latencyMS *float64
		if nh.Times.SRTT != "" {
			if srttVal, err := strconv.ParseFloat(nh.Times.SRTT, 64); err == nil {
				ms := math.Round((srttVal/1000.0)*100) / 100
				latencyMS = &ms
			}
		}

		var openPorts []model.Port
		for _, p := range nh.Ports.Ports {
			if p.State.State == "open" {
				service := p.Service.Name
				if service == "" {
					service = "unknown"
				}
				openPorts = append(openPorts, model.Port{
					Port:    p.PortID,
					Service: service,
					State:   p.State.State,
				})
			}
		}

		firstSeen := seenAt
		if recorded, ok := firstSeenMap[ip]; ok && recorded != "" {
			firstSeen = recorded
		}

		hosts = append(hosts, model.Host{
			IP:        ip,
			MAC:       mac,
			Hostname:  hostname,
			OSGuess:   osGuess,
			LatencyMS: latencyMS,
			OpenPorts: openPorts,
			FirstSeen: firstSeen,
		})
	}

	netutil.SortHostsByIP(hosts)
	return hosts, nil
}

func (s *NmapScanner) buildArgs(subnet string) []string {
	// Base arguments matching Python: -T4 -sV --top-ports 100
	args := []string{"-oX", "-", "-T4"}
	if IsRoot() {
		args = append(args, "-O")
	}
	args = append(args, "-sV", "--top-ports", "100", subnet)
	return args
}

// Scan executes nmap with context cancellation support and parses the results.
func (s *NmapScanner) Scan(ctx context.Context, subnet string, firstSeenMap map[string]string, seenAt string) ([]model.Host, error) {
	if err := CheckNmapBinary(); err != nil {
		return nil, err
	}

	args := s.buildArgs(subnet)
	cmd := exec.CommandContext(ctx, s.binaryPath, args...)
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return cmd.Process.Signal(syscall.SIGTERM)
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdout pipe for nmap: %w", err)
	}

	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start nmap: %w", err)
	}

	hosts, parseErr := ParseNmapXML(stdout, firstSeenMap, seenAt)

	waitErr := cmd.Wait()

	if ctx.Err() != nil {
		return nil, fmt.Errorf("nmap scan cancelled: %w", ctx.Err())
	}

	if waitErr != nil {
		if parseErr != nil {
			return nil, fmt.Errorf("nmap failed (%v): %s", waitErr, stderrBuf.String())
		}
	}

	if parseErr != nil {
		return nil, parseErr
	}

	return hosts, nil
}
