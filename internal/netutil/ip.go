package netutil

import (
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"netsnap/internal/model"
)

// CompareIPs compares two IP address strings.
// It prioritizes netip.Addr.Compare and falls back to chunk comparison
// if either address cannot be parsed as a standard IP.
func CompareIPs(a, b string) int {
	addrA, errA := netip.ParseAddr(a)
	addrB, errB := netip.ParseAddr(b)

	if errA == nil && errB == nil {
		return addrA.Compare(addrB)
	}

	// Fallback chunk comparison matching Python ip_sort_key logic
	chunksA := strings.Split(a, ".")
	chunksB := strings.Split(b, ".")

	maxLen := len(chunksA)
	if len(chunksB) > maxLen {
		maxLen = len(chunksB)
	}

	for i := 0; i < maxLen; i++ {
		valA := 999
		if i < len(chunksA) {
			if num, err := strconv.Atoi(chunksA[i]); err == nil {
				valA = num
			}
		}

		valB := 999
		if i < len(chunksB) {
			if num, err := strconv.Atoi(chunksB[i]); err == nil {
				valB = num
			}
		}

		if valA != valB {
			if valA < valB {
				return -1
			}
			return 1
		}
	}

	return 0
}

// SortHostsByIP sorts a slice of Host structs in-place by their IP addresses.
func SortHostsByIP(hosts []model.Host) {
	sort.Slice(hosts, func(i, j int) bool {
		return CompareIPs(hosts[i].IP, hosts[j].IP) < 0
	})
}

// GetLocalIP attempts to discover the outbound IP by dialing a public UDP address.
// This does not send actual traffic. If it fails, "127.0.0.1" is returned.
func GetLocalIP() string {
	conn, err := net.DialTimeout("udp", "8.8.8.8:80", 2*time.Second)
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()

	localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || localAddr.IP == nil {
		return "127.0.0.1"
	}

	return localAddr.IP.String()
}

// DeriveSubnetFromIP returns a fallback /24 CIDR for an IPv4 address.
func DeriveSubnetFromIP(ip string) string {
	octets := strings.Split(ip, ".")
	if len(octets) != 4 {
		return fmt.Sprintf("%s/24", ip)
	}
	return fmt.Sprintf("%s.%s.%s.0/24", octets[0], octets[1], octets[2])
}

// GetLocalSubnet inspects the local network interfaces to determine the CIDR
// subnet of the active default outbound interface.
func GetLocalSubnet() string {
	localIPStr := GetLocalIP()
	if localIPStr == "127.0.0.1" {
		return "127.0.0.0/8"
	}

	localIP := net.ParseIP(localIPStr)
	if localIP == nil {
		return DeriveSubnetFromIP(localIPStr)
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return DeriveSubnetFromIP(localIPStr)
	}

	for _, iface := range interfaces {
		// Skip loopback and down interfaces
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}

			// Check for exact IPv4 match
			if ipNet.IP.To4() != nil && ipNet.IP.Equal(localIP) {
				network := ipNet.IP.Mask(ipNet.Mask)
				ones, _ := ipNet.Mask.Size()
				return fmt.Sprintf("%s/%d", network.String(), ones)
			}
		}
	}

	return DeriveSubnetFromIP(localIPStr)
}
