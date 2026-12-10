package libmihomo

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"

	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

var (
	mu      sync.Mutex
	running bool
)

func init() {
	if runtime.GOOS == "ios" {
		// Tune Go runtime memory budget for iOS NEPacketTunnelProvider (50 MB ceiling).
		debug.SetMemoryLimit(36 * 1024 * 1024)
		debug.SetGCPercent(15)
	} else {
		// macOS NEPacketTunnelProvider has ample memory for high throughput & large rule-sets.
		debug.SetMemoryLimit(256 * 1024 * 1024)
		debug.SetGCPercent(50)
	}
}

// Version returns the embedded mihomo core version string.
func Version() string {
	return C.Version
}

// SetHomeDir sets mihomo's working directory (App Group shared container on macOS/iOS).
func SetHomeDir(homeDir string) {
	if homeDir != "" {
		C.SetHomeDir(homeDir)
	}
}

// Start initializes and starts mihomo inside NEPacketTunnelProvider (macOS & iOS).
// When tunFd > 0, TUN mode binds directly to the PacketTunnel utun file descriptor.
func Start(homeDir string, configYaml string, tunFd int, controllerAddr string, secret string) error {
	mu.Lock()
	defer mu.Unlock()

	if homeDir != "" {
		C.SetHomeDir(homeDir)
	}

	cfg, err := executor.ParseWithBytes([]byte(configYaml))
	if err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	if tunFd > 0 {
		cfg.General.Tun.Enable = true
		cfg.General.Tun.FileDescriptor = tunFd
		cfg.General.Tun.AutoRoute = false
		cfg.General.Tun.AutoDetectInterface = false
		cfg.General.Tun.Device = "utun"
		if cfg.General.Tun.Stack == 0 {
			cfg.General.Tun.Stack = C.TunGvisor
		}
	}

	if controllerAddr != "" {
		cfg.Controller.ExternalController = controllerAddr
	}
	if secret != "" {
		cfg.Controller.Secret = secret
	}

	hub.ApplyConfig(cfg)
	running = true
	return nil
}

// Reload applies a new YAML configuration to the running mihomo instance.
func Reload(configYaml string, tunFd int, controllerAddr string, secret string) error {
	return Start("", configYaml, tunFd, controllerAddr, secret)
}

// Stop shuts down mihomo listeners and reclaims memory.
func Stop() {
	mu.Lock()
	defer mu.Unlock()

	if running {
		executor.Shutdown()
		running = false
	}
	runtime.GC()
	debug.FreeOSMemory()
}

// IsRunning reports whether mihomo is currently active.
func IsRunning() bool {
	mu.Lock()
	defer mu.Unlock()
	return running
}

// ForceGC triggers garbage collection and releases memory back to the OS.
func ForceGC() {
	runtime.GC()
	debug.FreeOSMemory()
}

// MemoryBytes returns current Go heap allocated bytes.
func MemoryBytes() int64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.Alloc)
}

type trafficSnapshot struct {
	Up        int64  `json:"up"`
	Down      int64  `json:"down"`
	UpTotal   int64  `json:"upTotal"`
	DownTotal int64  `json:"downTotal"`
	Memory    uint64 `json:"memory"`
}

// TrafficJSON returns current throughput and totals as JSON.
func TrafficJSON() string {
	up, down := statistic.DefaultManager.Now()
	upTotal, downTotal := statistic.DefaultManager.Total()
	snap := trafficSnapshot{
		Up:        up,
		Down:      down,
		UpTotal:   upTotal,
		DownTotal: downTotal,
		Memory:    statistic.DefaultManager.Memory(),
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// ValidateConfig checks whether a YAML configuration parses cleanly.
func ValidateConfig(configYaml string) string {
	if _, err := executor.ParseWithBytes([]byte(configYaml)); err != nil {
		return err.Error()
	}
	return ""
}