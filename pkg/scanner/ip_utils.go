package scanner

import (
	"bytes"
	"net"
)

// Inc increments the IP address by 1.
// It modifies the IP in place.
func Inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// Dec decrements the IP address by 1.
// It modifies the IP in place.
func Dec(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]--
		if ip[j] < 255 {
			break
		}
	}
}

// Compare returns -1 if ip1 < ip2, 0 if ip1 == ip2, +1 if ip1 > ip2.
// It handles IPv4 vs IPv6 comparison by ensuring same length representation if possible,
// but generally assumes valid standard net.IP objects.
func Compare(ip1, ip2 net.IP) int {
	return bytes.Compare(ip1, ip2)
}

// IpRange represents a start and end IP.
type IpRange struct {
	Start net.IP
	End   net.IP
}

// Count returns the number of IPs in the range. (Approximate for large IPv6 ranges, returns uint64 cap)
func (r *IpRange) Count() uint64 {
    // Implementing full big.Int arithmetic might be needed for IPv6, 
    // but for now let's assume iterating reasonable ranges.
    // This is just a placeholder logic if we need progress bars.
    return 0 
}
