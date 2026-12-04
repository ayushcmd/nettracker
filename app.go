package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	psnet "github.com/shirou/gopsutil/v3/net"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows/registry"
)

type App struct {
	ctx context.Context
	statsMu sync.Mutex
	sampler counterSampler
	startupMu sync.Mutex
}

func NewApp() *App { return &App{} }

func ensureSingleInstance() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createMutex := kernel32.NewProc("CreateMutexW")
	name, _ := syscall.UTF16PtrFromString("NetTrackerSingleInstance")
	handle, _, err := createMutex.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		log.Printf("CreateMutexW: %v", err)
		return false
	}
	if err == syscall.Errno(183) {
		_ = syscall.CloseHandle(syscall.Handle(handle))
		return false
	}
	// Keep the original handle open for the lifetime of this process.
	return true
}

func readCounters() (map[string]byteCounters, error) {
	counters, err := psnet.IOCounters(true)
	if err != nil { return nil, err }
	if len(counters) == 0 { return nil, errors.New("no network counters available") }
	result := make(map[string]byteCounters, len(counters))
	for _, c := range counters {
		result[c.Name] = byteCounters{recv: c.BytesRecv, sent: c.BytesSent}
	}
	return result, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.statsMu.Lock()
	defer a.statsMu.Unlock()
	if counters, err := readCounters(); err == nil {
		a.sampler.update(counters, time.Now())
	}
}

// Wails owns the topmost state. Only apply the taskbar style once the main
// window is ready. The callback is a single static function, not a closure
// allocated every second.
var (
	user32 = syscall.NewLazyDLL("user32.dll")
	enumWindows = user32.NewProc("EnumWindows")
	getWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	getWindowText = user32.NewProc("GetWindowTextW")
	getWindowLong = user32.NewProc("GetWindowLongW")
	setWindowLong = user32.NewProc("SetWindowLongW")
	setWindowPos = user32.NewProc("SetWindowPos")
	hideCallback = syscall.NewCallback(hideMainWindow)
)

func hideMainWindow(hwnd, _ uintptr) uintptr {
	var pid uint32
	getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != uint32(os.Getpid()) { return 1 }
	var title [256]uint16
	getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	if syscall.UTF16ToString(title[:]) != "NetTracker" { return 1 }

	const (
		gwlExStyle = uintptr(0xFFFFFFEC)
		wsExToolWindow = uintptr(0x00000080)
		wsExAppWindow = uintptr(0x00040000)
		swpNoSize = uintptr(0x0001)
		swpNoMove = uintptr(0x0002)
		swpNoZOrder = uintptr(0x0004)
		swpNoActivate = uintptr(0x0010)
		swpFrameChanged = uintptr(0x0020)
	)
	style, _, _ := getWindowLong.Call(hwnd, gwlExStyle)
	previous, _, err := setWindowLong.Call(hwnd, gwlExStyle, (style &^ wsExAppWindow) | wsExToolWindow)
	if previous == 0 && err != syscall.Errno(0) {
		log.Printf("SetWindowLongW: %v", err)
	}
	ok, _, err := setWindowPos.Call(hwnd, 0, 0, 0, 0, 0,
		swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged)
	if ok == 0 { log.Printf("SetWindowPos: %v", err) }
	return 0
}

func (a *App) domReady(_ context.Context) {
	enumWindows.Call(hideCallback, 0)
}

func (a *App) OpenSettings() {
	wailsruntime.WindowSetSize(a.ctx, 300, 480)
}

func (a *App) CloseSettings(barWidth int) {
	if barWidth < 200 { barWidth = 200 }
	wailsruntime.WindowSetSize(a.ctx, barWidth, 36)
}

const runKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Run"
const startupName = "NetTracker"

func (a *App) SetStartup(enable bool) (bool, error) {
	a.startupMu.Lock()
	defer a.startupMu.Unlock()
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil { return false, err }
	defer key.Close()
	if enable {
		exe, err := os.Executable()
		if err != nil { return false, err }
		err = key.SetStringValue(startupName, "\""+exe+"\"")
		if err != nil { return false, err }
	} else if err := key.DeleteValue(startupName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return false, err
	}
	return true, nil
}

// GetStartup reports whether this executable is registered to start at sign-in.
// Windows Startup Apps can independently disable registered entries.
func (a *App) GetStartup() (bool, error) {
	a.startupMu.Lock()
	defer a.startupMu.Unlock()
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) { return false, nil }
	if err != nil { return false, err }
	defer key.Close()
	command, _, err := key.GetStringValue(startupName)
	if errors.Is(err, registry.ErrNotExist) { return false, nil }
	if err != nil { return false, err }
	exe, err := os.Executable()
	if err != nil { return false, err }
	return strings.EqualFold(command, "\""+exe+"\"") ||
		(!strings.ContainsAny(exe, " \t") && strings.EqualFold(command, exe)), nil
}

type NetStats struct {
	DownloadSpeed string `json:"downloadSpeed"`
	UploadSpeed string `json:"uploadSpeed"`
	DownloadUnit string `json:"downloadUnit"`
	UploadUnit string `json:"uploadUnit"`
	TotalRecv string `json:"totalRecv"`
	TotalSent string `json:"totalSent"`
	Ping string `json:"ping"`
	Connections int `json:"connections"`
}

func formatSpeed(bytesPerSec float64) (string, string) {
	if bytesPerSec >= 1024*1024*1024 {
		return fmt.Sprintf("%.1f", bytesPerSec/1024/1024/1024), "GB/s"
	}
	if bytesPerSec >= 1024*1024 {
		return fmt.Sprintf("%.1f", bytesPerSec/1024/1024), "MB/s"
	}
	return fmt.Sprintf("%.1f", bytesPerSec/1024), "KB/s"
}

func formatBytes(bytes uint64) string {
	if bytes >= 1024*1024*1024*1024 {
		return fmt.Sprintf("%.2f TB", float64(bytes)/1024/1024/1024/1024)
	}
	if bytes >= 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB", float64(bytes)/1024/1024/1024)
	}
	if bytes >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(bytes)/1024/1024)
	}
	return fmt.Sprintf("%.0f KB", float64(bytes)/1024)
}

// Throughput and session totals are sampled independently of slow optional
// metrics. Lock the read and update together, even if bindings run concurrently.
func (a *App) GetNetStats() NetStats {
	a.statsMu.Lock()
	defer a.statsMu.Unlock()
	counters, err := readCounters()
	down, up := "—", "—"
	var downUnit, upUnit string
	if err == nil {
		d, u := a.sampler.update(counters, time.Now())
		down, downUnit = formatSpeed(d)
		up, upUnit = formatSpeed(u)
	}
	return NetStats{
		DownloadSpeed: down, UploadSpeed: up,
		DownloadUnit: downUnit, UploadUnit: upUnit,
		TotalRecv: formatBytes(a.sampler.totalRecv),
		TotalSent: formatBytes(a.sampler.totalSent),
		Ping: "—", Connections: -1,
	}
}

// Count established TCP connections, not listening sockets or UDP endpoints.
func (a *App) GetConnections() (int, error) {
	conns, err := psnet.Connections("tcp")
	if err != nil { return 0, err }
	count := 0
	for _, conn := range conns {
		if strings.EqualFold(conn.Status, "ESTABLISHED") { count++ }
	}
	return count, nil
}

var pingTime = regexp.MustCompile(`(?i)([=<])\s*([0-9]+)\s*ms\b`)

func (a *App) GetPing() string {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping", "-n", "1", "-w", "1000", "8.8.8.8")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil { return "—" }
	// Match the RTT on an echo reply, not the localized summary statistics.
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(strings.ToUpper(line), "TTL=") { continue }
		match := pingTime.FindStringSubmatch(line)
		if len(match) != 3 { continue }
		if match[1] == "<" { return "<"+match[2]+"ms" }
		return match[2]+"ms"
	}
	return "—"
}

func (a *App) GetLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil { return "unknown" }
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil { return ipnet.IP.String() }
		}
	}
	return "unknown"
}
