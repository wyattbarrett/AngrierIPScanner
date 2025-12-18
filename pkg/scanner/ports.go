package scanner

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CommonPorts is a default list if none provided
var CommonPorts = []int{21, 22, 23, 80, 443, 3389, 8080}

// PortScanResult holds result for a single port
type PortScanResult struct {
	Port   int
	Open   bool
	Banner string
}

// ParsePorts parses a string like "80, 443, 8000-8005" into a slice of integers
func ParsePorts(input string) ([]int, error) {
	var ports []int
	if strings.TrimSpace(input) == "" {
		return nil, nil // Return empty if input is empty
	}
	parts := strings.Split(input, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("invalid range: %s", part)
			}
			start, err := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			if err != nil {
				return nil, err
			}
			end, err := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err != nil {
				return nil, err
			}
			if start > end {
				return nil, fmt.Errorf("invalid range: start > end in %s", part)
			}
			for i := start; i <= end; i++ {
				ports = append(ports, i)
			}
		} else {
			p, err := strconv.Atoi(part)
			if err != nil {
				return nil, err
			}
			ports = append(ports, p)
		}
	}
	// Deduplicate and sort
	uniqueMap := make(map[int]bool)
	var uniquePorts []int
	for _, p := range ports {
		if !uniqueMap[p] && p > 0 && p <= 65535 {
			uniqueMap[p] = true
			uniquePorts = append(uniquePorts, p)
		}
	}
	sort.Ints(uniquePorts)
	return uniquePorts, nil
}

// GrabBanner attempts to connect to the port and read the first 256 bytes
func GrabBanner(ip string, port int, timeout time.Duration) string {
	target := fmt.Sprintf("%s:%d", ip, port)
	conn, err := net.DialTimeout("tcp", target, timeout)
	if err != nil {
		return ""
	}
	defer conn.Close()

	// Set read timeout
	conn.SetReadDeadline(time.Now().Add(timeout))

	buffer := make([]byte, 256)
	n, err := conn.Read(buffer)
	if err != nil && n == 0 {
		return ""
	}

	// Clean up the banner (remove non-printable chars or just trim)
	banner := string(buffer[:n])
	// Replace newlines with spaces for compact display
	banner = strings.ReplaceAll(banner, "\n", " ")
	banner = strings.ReplaceAll(banner, "\r", "")
	banner = strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '.'
		}
		return r
	}, banner)

	return strings.TrimSpace(banner)
}

// ScanPorts scans the specified ports for the given IP
func ScanPorts(ip string, ports []int, concurrency int, timeout time.Duration) string {
	if len(ports) == 0 {
		return ""
	}

	resultsChan := make(chan PortScanResult, len(ports))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for _, p := range ports {
		wg.Add(1)
		go func(port int) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			target := fmt.Sprintf("%s:%d", ip, port)
			conn, err := net.DialTimeout("tcp", target, timeout)
			if err == nil {
				conn.Close()
				// Grab banner
				banner := GrabBanner(ip, port, 1*time.Second) // shorter timeout for banner
				resultsChan <- PortScanResult{Port: port, Open: true, Banner: banner}
			}
		}(p)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var results []PortScanResult
	for res := range resultsChan {
		results = append(results, res)
	}

	// Sort by port
	sort.Slice(results, func(i, j int) bool {
		return results[i].Port < results[j].Port
	})

	if len(results) == 0 {
		return ""
	}

	var strParts []string
	for _, r := range results {
		if r.Banner != "" {
			strParts = append(strParts, fmt.Sprintf("%d (%s)", r.Port, r.Banner))
		} else {
			strParts = append(strParts, fmt.Sprintf("%d", r.Port))
		}
	}

	// Truncate if too long?
	finalStr := strings.Join(strParts, ", ")
	return finalStr
}
