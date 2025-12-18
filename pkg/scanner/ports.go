package scanner

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

var CommonPorts = []int{21, 22, 23, 80, 443, 3389, 8080}

func ScanPorts(ip string) string {
	var openPorts []string
	var wg sync.WaitGroup
	var mutex sync.Mutex

	timeout := 500 * time.Millisecond

	for _, port := range CommonPorts {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			target := fmt.Sprintf("%s:%d", ip, p)
			conn, err := net.DialTimeout("tcp", target, timeout)
			if err == nil {
				conn.Close()
				mutex.Lock()
				openPorts = append(openPorts, fmt.Sprintf("%d", p))
				mutex.Unlock()
			}
		}(port)
	}
	wg.Wait()

	if len(openPorts) == 0 {
		return "[n/a]"
	}
	return strings.Join(openPorts, ", ")
}
