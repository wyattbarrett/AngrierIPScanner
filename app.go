package main

import (
	"AngrierIPScanner/pkg/scanner"
	"context"
	"os/exec"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	Scanner    *scanner.Scanner
	cancelScan context.CancelFunc
	scanLock   sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		Scanner: scanner.NewScanner(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// StartScan starts the scan process
func (a *App) StartScan(startIP, endIP string) {
	a.scanLock.Lock()
	if a.cancelScan != nil {
		a.cancelScan()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelScan = cancel
	a.scanLock.Unlock()

	// Emit status
	runtime.EventsEmit(a.ctx, "scanStatus", "Scanning...")

	go func() {
		// Run scan with 100 concurrency
		err := a.Scanner.ScanRange(ctx, startIP, endIP, 100, func(res scanner.ScanResult) {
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
