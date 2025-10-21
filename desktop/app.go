//go:build windows
// +build windows

package main

import (
	"context"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx             context.Context
	lastExe         string
	startTime       time.Time
	windowDurations map[string]time.Duration
	stopCh          chan struct{}
}

func NewApp() *App {
	return &App{
		windowDurations: make(map[string]time.Duration),
		stopCh:          make(chan struct{}),
	}
}

// --- Windows API setup ---
var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	psapi                        = syscall.NewLazyDLL("psapi.dll")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procGetModuleBaseNameW       = psapi.NewProc("GetModuleBaseNameW")
)

const (
	PROCESS_QUERY_INFORMATION = 0x0400
	PROCESS_VM_READ           = 0x0010
)

type WindowInfo struct {
	ExeName string
	Title   string
}

func getForegroundWindow() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

func getWindowTitle(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func getExeNameFromHwnd(hwnd uintptr) string {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

	handle, _, _ := procOpenProcess.Call(
		uintptr(PROCESS_QUERY_INFORMATION|PROCESS_VM_READ),
		0,
		uintptr(pid),
	)
	if handle == 0 {
		return ""
	}
	defer procCloseHandle.Call(handle)

	buf := make([]uint16, 260)
	procGetModuleBaseNameW.Call(handle, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

// --- основной цикл ---
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.startTime = time.Now()

	go a.pollActiveWindow()
}

func (a *App) shutdown(ctx context.Context) {
	close(a.stopCh)
}

func (a *App) pollActiveWindow() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hwnd := getForegroundWindow()
			if hwnd == 0 {
				continue
			}
			title := getWindowTitle(hwnd)
			exe := getExeNameFromHwnd(hwnd)
			if exe == "" {
				continue
			}

			// если окно сменилось
			if exe != a.lastExe {
				if a.lastExe != "" {
					a.windowDurations[a.lastExe] += time.Since(a.startTime)
				}
				a.lastExe = exe
				a.startTime = time.Now()

				info := WindowInfo{ExeName: exe, Title: title}
				runtime.EventsEmit(a.ctx, "active-window-changed", info)
			}

			runtime.EventsEmit(a.ctx, "window-stats", a.windowDurations)

		case <-a.stopCh:
			return
		}
	}
}
