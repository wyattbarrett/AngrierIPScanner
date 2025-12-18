package main

import (
	"AngrierIPScanner/pkg/config"
	"AngrierIPScanner/pkg/scanner"
	"context"
	"os/exec"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	Scanner    *scanner.Scanner
	Config     *config.AppConfig
	cancelScan context.CancelFunc
	scanLock   sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	// Load config
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		cfg = config.DefaultConfig()
	}

	// Load OUI DB (best effort)
	scanner.LoadOUIDB("manuf.txt")

	return &App{
		Scanner: scanner.NewScanner(),
		Config:  cfg,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetConfig returns the current configuration
func (a *App) GetConfig() *config.AppConfig {
	return a.Config
}

// SaveConfig saves the configuration
func (a *App) SaveConfig(cfg config.AppConfig) error {
	a.Config = &cfg // Update in-memory
	return config.SaveConfig("config.json", &cfg)
}

// StartScan starts the scan process
func (a *App) StartScan(startIP, endIP string, portsString string, ipConcurrency int, portConcurrency int) {
	a.scanLock.Lock()
	if a.cancelScan != nil {
		a.cancelScan()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelScan = cancel
	a.scanLock.Unlock()

	// Configure Scanner
	a.Scanner.Configure(a.Config.PingMethod)

	// Parse ports
	ports, _ := scanner.ParsePorts(portsString)

	// Defaults/Safeguards
	if ipConcurrency <= 0 {
		ipConcurrency = a.Config.MaxThreads
	}
	if portConcurrency <= 0 {
		portConcurrency = a.Config.PortConcurrency
	}

	timeout := time.Duration(a.Config.TimeoutMs) * time.Millisecond
	if timeout == 0 {
		timeout = 2000 * time.Millisecond
	}

	// Emit status
	runtime.EventsEmit(a.ctx, "scanStatus", "Scanning...")

	go func() {
		// Run scan
		err := a.Scanner.ScanRange(ctx, startIP, endIP, ports, ipConcurrency, portConcurrency, timeout, func(res scanner.ScanResult) {
			// Filter if needed
			if a.Config.ShowAliveOnly && !res.IsUp {
				return
			}
			if !a.Config.ShowMacVendor {
				res.MacVendor = ""
			}
			runtime.EventsEmit(a.ctx, "scanResult", res)
		})

		if err != nil {
			runtime.EventsEmit(a.ctx, "scanError", err.Error())
		} else {
			select {
			case <-ctx.Done():
				runtime.EventsEmit(a.ctx, "scanStatus", "Stopped")
			default:
				runtime.EventsEmit(a.ctx, "scanStatus", "Done")
			}
			runtime.EventsEmit(a.ctx, "scanComplete", true)
		}
	}()
}

// StopScan cancels the current scan
func (a *App) StopScan() {
	a.scanLock.Lock()
	defer a.scanLock.Unlock()
	if a.cancelScan != nil {
		a.cancelScan()
		a.cancelScan = nil
	}
}

// OpenShare opens the Windows explorer for the given IP
func (a *App) OpenShare(ip string) {
	if ip == "" {
		return
	}
	// Windows only for now as per Context
	exec.Command("explorer.exe", "\\\\"+ip).Start()
}

// GetLocalRange returns the detected local subnet start/end IPs
func (a *App) GetLocalRange() [2]string {
	start, end, err := scanner.GetLocalNetworkRange()
	if err != nil {
		// Fallback or empty
		return [2]string{"192.168.1.0", "192.168.1.255"}
	}
	return [2]string{start, end}
}

// RunPing opens a terminal and pings the target IP
func (a *App) RunPing(ip string) {
	if ip == "" {
		return
	}
	// Windows: start cmd /k ping -t <ip>
	exec.Command("cmd", "/c", "start", "ping", "-t", ip).Start()
}

// RunCommand executes a custom command
func (a *App) RunCommand(cmdStr string) {
	if cmdStr == "" {
		return
	}
	// Execute the command string
	// We use 'start' to open it or run it.
	// The prompt implies running a command, potentially a shell command.
	// If the user does "ping %h", we want to run that.
	// If they do "echo %h", we want to likely see it?
	// For "allows users to input a shell command", running it via cmd /c start is safest to ensure visual feedback if it is a GUI or CLI tool.
	exec.Command("cmd", "/c", "start", "cmd", "/c", cmdStr+" & pause").Start()
}
