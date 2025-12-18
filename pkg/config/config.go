package config

import (
	"encoding/json"
	"os"
)

type AppConfig struct {
	// Scanning
	MaxThreads  int    `json:"maxThreads"`
	TimeoutMs   int    `json:"timeoutMs"`
	PingMethod  string `json:"pingMethod"` // "ICMP", "TCP", "UDP"
	ThreadDelay int    `json:"threadDelay"`

	// Ports
	DefaultPorts    string `json:"defaultPorts"`
	PortConcurrency int    `json:"portConcurrency"`

	// Display
	ShowAliveOnly bool `json:"showAliveOnly"`
	ShowMacVendor bool `json:"showMacVendor"`
}

func DefaultConfig() *AppConfig {
	return &AppConfig{
		MaxThreads:      100,
		TimeoutMs:       2000,
		PingMethod:      "ICMP",
		ThreadDelay:     20,
		DefaultPorts:    "80, 443, 8080",
		PortConcurrency: 50,
		ShowAliveOnly:   false,
		ShowMacVendor:   true,
	}
}

func LoadConfig(path string) (*AppConfig, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig(), err
	}

	var cfg AppConfig
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return DefaultConfig(), nil
	}
	return &cfg, nil
}

func SaveConfig(path string, cfg *AppConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
