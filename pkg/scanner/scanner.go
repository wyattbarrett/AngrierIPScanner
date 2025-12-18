package scanner

import (
	"context"
	"net"
	"sync"
	"time"
)

type ScanResult struct {
	IP        string
	Hostname  string
	Latency   string
	TTL       string
	Ports     string
	MacAddr   string
	MacVendor string
	IsUp      bool
}

type Scanner struct {
	Pinger Pinger
}

func NewScanner() *Scanner {
	return &Scanner{
		Pinger: NewHybridPinger(),
	}
}

// Configure sets the pinger method
func (s *Scanner) Configure(pingMethod string) {
	if hp, ok := s.Pinger.(*HybridPinger); ok {
		hp.Method = pingMethod
	}
}

// ScanRange scans the given range and sends results to the callback.
// It runs concurrently with the specified concurrency level.
// It respects the provided context for cancellation.
func (s *Scanner) ScanRange(ctx context.Context, startIP, endIP string, ports []int, ipConcurrency int, portConcurrency int, timeout time.Duration, callback func(ScanResult)) error {
	start := net.ParseIP(startIP)
	end := net.ParseIP(endIP)

	if start == nil || end == nil {
		return &net.ParseError{Type: "IP Address", Text: "Invalid Start or End IP"}
	}

	// Job channel
	ipChan := make(chan net.IP, ipConcurrency)
	var wg sync.WaitGroup

	// Worker pool
	for i := 0; i < ipConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range ipChan {
				select {
				case <-ctx.Done():
					return
				default:
					s.scanIP(ip, ports, portConcurrency, timeout, callback)
				}
			}
		}()
	}

	// Producer
	go func() {
		defer close(ipChan)
		// We need to copy IP because Inc modifies in place
		curr := make(net.IP, len(start))
		copy(curr, start)

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			// Push copy of IP to worker
			toScan := make(net.IP, len(curr))
			copy(toScan, curr)

			select {
			case ipChan <- toScan:
			case <-ctx.Done():
				return
			}

			if Compare(curr, end) >= 0 {
				break
			}
			Inc(curr)
		}
	}()

	wg.Wait()
	return nil
}

func (s *Scanner) scanIP(ip net.IP, ports []int, portConcurrency int, timeout time.Duration, callback func(ScanResult)) {
	latency, _, err := s.Pinger.Ping(ip, timeout)
	isUp := err == nil

	latStr := ""
	macAddr := "[n/a]"
	macVendor := ""
	portsStr := "[n/a]"
	hostname := "[n/a]"

	if isUp {
		latStr = latency.String()

		// MAC Address (Try ARP)
		mac, err2 := getMacAddress(ip.String())
		if err2 == nil {
			macAddr = mac
			macVendor = GetVendor(mac)
		}

		// Ports
		// Use a reasonable timeout for ports (e.g. half of ping timeout or fixed?)
		// Let's use 500ms or derived.
		portTimeout := 500 * time.Millisecond
		if timeout < portTimeout {
			portTimeout = timeout
		}
		portsStr = ScanPorts(ip.String(), ports, portConcurrency, portTimeout)
		if portsStr == "" {
			portsStr = "[n/a]"
		}

		// Hostname resolution
		names, _ := net.LookupAddr(ip.String())
		if len(names) > 0 {
			hostname = names[0]
		}
	} else if err == nil {
		// Technically unexpected if isUp is true, but handle edge cases
	}

	callback(ScanResult{
		IP:        ip.String(),
		Hostname:  hostname,
		Latency:   latStr,
		TTL:       "N/A",
		Ports:     portsStr,
		MacAddr:   macAddr,
		MacVendor: macVendor,
		IsUp:      isUp,
	})
}
