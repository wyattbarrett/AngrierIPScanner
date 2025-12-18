package scanner

import "strings"

// Simple OUI map - In production this should be a larger external file or sqlite
var ouiMap = map[string]string{
	"B4:10:7B": "Texas Instruments",
	"64:62:66": "IEEE", // As seen in screenshot
	"18:66:DA": "Dell",
	"02:42:C0": "Docker/Virtual", // Common for containers
	"60:22:32": "Ubiquiti",
	"D0:21:F9": "Ubiquiti",
	"74:83:C2": "Ubiquiti",
	"E0:D5:5E": "GIGA-BYTE",
	"CC:6A:10": "The Chamberlain Group", // Garage openers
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
	"3A:03:24": "Google/Nest", // Often seen
	"34:AB:95": "Espressif",
	"C4:3D:1A": "Intel Corporate",
	"90:CA:FA": "Google",
	"60:74:F4": "Private",
	"3C:F0:83": "Arcadyan",
}

func GetVendor(mac string) string {
	if len(mac) < 8 {
		return "[n/a]"
	}
	// Normalizing to XX:XX:XX
	prefix := strings.ToUpper(mac[0:8])
	if vendor, ok := ouiMap[prefix]; ok {
		return vendor
	}
	return "[n/a]"
}
