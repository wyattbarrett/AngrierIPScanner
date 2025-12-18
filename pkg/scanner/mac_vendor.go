package scanner

import (
	"bufio"
	"os"
	"strings"
	"sync"
)

var (
	vendorMap = make(map[string]string)
	mapLock   sync.RWMutex
)

// Initialize with some defaults
func init() {
	defaults := map[string]string{
		"B4:10:7B": "Texas Instruments",
		"64:62:66": "IEEE",
		"18:66:DA": "Dell",
		"02:42:C0": "Docker/Virtual",
		"60:22:32": "Ubiquiti",
		"D0:21:F9": "Ubiquiti",
		"74:83:C2": "Ubiquiti",
		"E0:D5:5E": "GIGA-BYTE",
		"CC:6A:10": "The Chamberlain Group",
		"7C:78:B2": "Wyze Labs",
		"2C:AA:8E": "Wyze Labs",
		"D0:3F:27": "Wyze Labs",
		"5C:A6:E6": "TP-Link",
		"38:1A:52": "Seiko Epson",
		"8C:49:62": "Roku",
		"D4:CF:F9": "Shenzhen SEI Robotics",
		"10:BF:67": "Amazon",
		"88:5F:98": "Amazon",
		"68:9A:87": "Amazon",
		"1C:12:B0": "Amazon",
		"70:87:A7": "Murata Manufacturing",
		"54:EF:44": "Lumi United",
		"3A:03:24": "Google/Nest",
		"34:AB:95": "Espressif",
		"C4:3D:1A": "Intel Corporate",
		"90:CA:FA": "Google",
		"60:74:F4": "Private",
		"3C:F0:83": "Arcadyan",
	}
	for k, v := range defaults {
		vendorMap[k] = v
	}
}

// LoadOUIDB loads the OUI database from a file (e.g. manuf format)
func LoadOUIDB(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	newMap := make(map[string]string)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Expected format: OUI <tab/space> ShortName <tab/space> LongName
		// e.g. 00:00:00    Xerox           Xerox Corporation
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			oui := fields[0]
			// OUI is typically XX:XX:XX. Normalized to upper.
			// Handle entries like 00-00-00 or 000000?
			// The IEEE standard uses dashes, Wireshark uses colons or dashes.
			// Let's normalize input OUI to XX:XX:XX
			cleanOUI := normalizeOUI(oui)
			if len(cleanOUI) == 8 { // XX:XX:XX
				// Use ShortName by default? Or construct full name?
				// User asked for Manufacturer name. Wireshark file has ShortName then LongName.
				// Let's capture ShortName or LongName if available.
				// fields[1] is short name. fields[2:] is long name (usually).
				name := fields[1]
				if len(fields) > 2 && !strings.HasPrefix(fields[2], "#") {
					// Check if we want long name. Let's just use ShortName for compactness in table
					// or join fields[1:]?
					// Usually fields[1] is the readable one like "Apple" or "Cisco".
					// fields[2] often matches fields[1] or is the full Corp name.
					// Let's stick to fields[1] for now, or fields[1:] if we want full.
					// Let's take fields[1] as the main one.
					name = fields[1]
				}
				newMap[cleanOUI] = name
			}
		}
	}

	mapLock.Lock()
	for k, v := range newMap {
		vendorMap[k] = v
	}
	mapLock.Unlock()

	return scanner.Err()
}

func GetVendor(mac string) string {
	if len(mac) < 8 {
		return "[n/a]"
	}
	// Normalizing to XX:XX:XX
	// Input might be XX-XX-XX-XX-XX-XX or XX:XX:XX:XX:XX:XX
	prefix := normalizeOUI(mac[0:8])

	mapLock.RLock()
	val, ok := vendorMap[prefix]
	mapLock.RUnlock()

	if ok {
		return val
	}
	return ""
}

func normalizeOUI(s string) string {
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "-", ":")
	s = strings.ReplaceAll(s, ".", ":")
	if len(s) > 8 {
		s = s[0:8]
	}
	return s
}
