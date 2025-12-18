package scanner

import (
	"fmt"
	"net"
)

// GetLocalNetworkRange returns the start and end IP of the primary local network.
func GetLocalNetworkRange() (string, string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", err
	}

	for _, i := range ifaces {
		// Skip down, loopback, or non-multicast interfaces
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := i.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			var mask net.IPMask

			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
				mask = v.Mask
			case *net.IPAddr:
				continue // Skip point-to-point
			}

			// We only want IPv4 for now
			ip = ip.To4()
			if ip == nil {
				continue
			}

			// Simple check: Usually we want the 192.168.x.x or 10.x.x.x or 172.x.x.x
			// But let's just take the first valid private-ish looking one that isn't link-local
			if ip.IsGlobalUnicast() {
				// Calculate range
				start, end := NetworkRange(ip, mask)
				return start.String(), end.String(), nil
			}
		}
	}

	return "", "", fmt.Errorf("no suitable network found")
}

// NetworkRange calculates the first and last IP of a subnet
func NetworkRange(ip net.IP, mask net.IPMask) (net.IP, net.IP) {
	ip = ip.To4()
	mask = mask[len(mask)-4:] // Ensure 4 bytes

	start := make(net.IP, 4)
	end := make(net.IP, 4)

	// Network address
	for i := 0; i < 4; i++ {
		start[i] = ip[i] & mask[i]
	}

	// Broadcast address
	for i := 0; i < 4; i++ {
		end[i] = start[i] | ^mask[i]
	}

	// Increment network to get first usable
	Inc(start)

	// Decrement broadcast to get last usable (usually)
	// Some scanners include broadcast, but usually user wants hosts.
	// Let's exclude broadcast for safety/convention or include it?
	// User requested "subnet", standard behavior is usually .0 to .255 or .1 to .254
	// Let's return the full range including .0 and .255 for "scan range" purposes
	// effectively undoing the inc/dec if we want full coverage.
	// Actually, AngryIP usually scans e.g. .0 to .255.
	// Let's reset start to network addr and end to broadcast for the range inputs.

	for i := 0; i < 4; i++ {
		start[i] = ip[i] & mask[i]
	}
	for i := 0; i < 4; i++ {
		end[i] = start[i] | ^mask[i]
	}

	return start, end
}
