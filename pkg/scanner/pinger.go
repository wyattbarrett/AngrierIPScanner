package scanner

import (
	"fmt"
	"net"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type Pinger interface {
	Ping(ip net.IP, timeout time.Duration) (time.Duration, int, error)
}

type HybridPinger struct {
	Method string // "ICMP", "TCP", "UDP"
}

func NewHybridPinger() *HybridPinger {
	return &HybridPinger{
		Method: "ICMP", // Default
	}
}

// Ping tries to ping based on the configure method
func (p *HybridPinger) Ping(ip net.IP, timeout time.Duration) (time.Duration, int, error) {
	if p.Method == "TCP" {
		rtt, err := p.tcpPing(ip, timeout)
		if err == nil {
			return rtt, 0, nil
		}
		return 0, 0, fmt.Errorf("tcp unreachable")
	}

	if p.Method == "UDP" {
		// Fallback to unprivileged ICMP as "UDP" proxy for now logic
		// or implement specific UDP packet logic later.
		// For now, let's map "UDP" to unprivileged ICMP
		rtt, ttl, err := p.icmpPing(ip, timeout, false)
		if err == nil {
			return rtt, ttl, nil
		}
		return 0, 0, fmt.Errorf("udp unreachable")
	}

	// Default ICMP (Hybrid approach: Privileged -> Unprivileged)
	rtt, ttl, err := p.icmpPing(ip, timeout, true)
	if err == nil {
		return rtt, ttl, nil
	}
	rtt, ttl, err = p.icmpPing(ip, timeout, false)
	if err == nil {
		return rtt, ttl, nil
	}

	return 0, 0, fmt.Errorf("host unreachable")
}

func (p *HybridPinger) icmpPing(ip net.IP, timeout time.Duration, privileged bool) (time.Duration, int, error) {
	pinger, err := probing.NewPinger(ip.String())
	if err != nil {
		return 0, 0, err
	}

	pinger.SetPrivileged(privileged)
	pinger.Count = 1
	pinger.Timeout = timeout

	err = pinger.Run()
	if err != nil {
		return 0, 0, err
	}

	stats := pinger.Statistics()
	if stats.PacketsRecv > 0 {
		return stats.AvgRtt, 0, nil
	}
	return 0, 0, fmt.Errorf("timeout")
}

func (p *HybridPinger) tcpPing(ip net.IP, timeout time.Duration) (time.Duration, error) {
	// Try Port 80
	target := fmt.Sprintf("%s:80", ip.String())
	start := time.Now()
	conn, err := net.DialTimeout("tcp", target, timeout)
	if err == nil {
		conn.Close()
		return time.Since(start), nil
	}

	// Try Port 443
	target = fmt.Sprintf("%s:443", ip.String())
	start = time.Now()
	conn, err = net.DialTimeout("tcp", target, timeout)
	if err == nil {
		conn.Close()
		return time.Since(start), nil
	}

	return 0, err
}
