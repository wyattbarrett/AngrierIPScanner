//go:build !windows

package scanner

import "fmt"

func getMacAddress(ipStr string) (string, error) {
	return "", fmt.Errorf("not implemented on linux yet")
}
