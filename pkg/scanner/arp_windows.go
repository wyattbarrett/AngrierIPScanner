package scanner

import (
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

// Windows-specific ARP implementation using iphlpapi.dll
var (
	modiphlpapi = syscall.NewLazyDLL("iphlpapi.dll")
	procSendARP = modiphlpapi.NewProc("SendARP")
)

func getMacAddress(ipStr string) (string, error) {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return "", fmt.Errorf("invalid IP")
	}

	// SendARP takes (DestIP, SrcIP, pMacAddr, PhyAddrLen)
	// IP must be uint32 (swapped equivalent for IPv4)

	// Convert IP to uint32
	ip4 := ip.To4()
	if ip4 == nil {
		return "", fmt.Errorf("not an ipv4 address")
	}

	destIP := uint32(ip4[3])<<24 | uint32(ip4[2])<<16 | uint32(ip4[1])<<8 | uint32(ip4[0])

	macAddr := make([]byte, 6)
	macAddrLen := uint32(len(macAddr))

	ret, _, _ := procSendARP.Call(
		uintptr(destIP),
		0,
		uintptr(unsafe.Pointer(&macAddr[0])),
		uintptr(unsafe.Pointer(&macAddrLen)),
	)

	if ret != 0 {
		return "", fmt.Errorf("SendARP failed with error code %d", ret)
	}

	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X",
		macAddr[0], macAddr[1], macAddr[2], macAddr[3], macAddr[4], macAddr[5]), nil
}
