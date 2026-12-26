//go:build windows

package main

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32DLL               = syscall.NewLazyDLL("user32.dll")
	procGetWindowLongPtrW   = user32DLL.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW   = user32DLL.NewProc("SetWindowLongPtrW")
	procGetWindowPlacement  = user32DLL.NewProc("GetWindowPlacement")
	procSetWindowPlacement  = user32DLL.NewProc("SetWindowPlacement")
	procMonitorFromWindow   = user32DLL.NewProc("MonitorFromWindow")
	procGetMonitorInfoW     = user32DLL.NewProc("GetMonitorInfoW")
	procSetWindowPos        = user32DLL.NewProc("SetWindowPos")
	procGetSystemMetrics    = user32DLL.NewProc("GetSystemMetrics")
	procIsZoomed            = user32DLL.NewProc("IsZoomed")
)

const (
	gwlStyle   = ^uintptr(15) // -16 (GWL_STYLE)
	gwlExStyle = ^uintptr(19) // -20 (GWL_EXSTYLE)

	wsOverlappedWindow = 0x00CF0000
	wsMaximize         = 0x01000000

	wsExDlgModalFrame = 0x00000001
	wsExWindowEdge    = 0x00000100
	wsExClientEdge    = 0x00000200
	wsExStaticEdge    = 0x00020000

	hwndTop = uintptr(0)

	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoZOrder      = 0x0004
	swpFrameChanged  = 0x0020
	swpShowWindow    = 0x0040
	swpNoOwnerZOrder = 0x0200

	monitorDefaultToNearest = 0x00000002

	smCxScreen = 0
	smCyScreen = 1
)

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type winPoint struct {
	X int32
	Y int32
}

type windowPlacement struct {
	Length           uint32
	Flags            uint32
	ShowCmd          uint32
	PtMinPosition    winPoint
	PtMaxPosition    winPoint
	RcNormalPosition winRect
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

type fullscreenController struct {
	mu            sync.Mutex
	hwnd          uintptr
	isFullscreen  bool
	prevStyle     uintptr
	prevExStyle   uintptr
	prevPlacement windowPlacement
	wasMaximized  bool
}

func newFullscreenController(hwnd uintptr) *fullscreenController {
	return &fullscreenController{hwnd: hwnd}
}

func (c *fullscreenController) IsFullscreen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isFullscreen
}

func (c *fullscreenController) ToggleFullscreen() (bool, error) {
	c.mu.Lock()
	next := !c.isFullscreen
	c.mu.Unlock()
	return c.SetFullscreen(next)
}

func (c *fullscreenController) SetFullscreen(enable bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.hwnd == 0 {
		return false, nil
	}
	if enable == c.isFullscreen {
		return c.isFullscreen, nil
	}

	if enable {
		style, _, _ := procGetWindowLongPtrW.Call(c.hwnd, gwlStyle)
		exStyle, _, _ := procGetWindowLongPtrW.Call(c.hwnd, gwlExStyle)
		zoomed, _, _ := procIsZoomed.Call(c.hwnd)

		wp := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
		_, _, _ = procGetWindowPlacement.Call(c.hwnd, uintptr(unsafe.Pointer(&wp)))

		c.prevStyle = style
		c.prevExStyle = exStyle
		c.prevPlacement = wp
		c.wasMaximized = zoomed != 0

		// Determine full bounds (including taskbar) of the monitor hosting this window
		var left, top, width, height int32
		hmon, _, _ := procMonitorFromWindow.Call(c.hwnd, monitorDefaultToNearest)
		mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
		if hmon != 0 {
			if ok, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); ok != 0 {
				left = mi.RcMonitor.Left
				top = mi.RcMonitor.Top
				width = mi.RcMonitor.Right - mi.RcMonitor.Left
				height = mi.RcMonitor.Bottom - mi.RcMonitor.Top
			}
		}
		if width <= 0 || height <= 0 {
			sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
			sh, _, _ := procGetSystemMetrics.Call(smCyScreen)
			left, top = 0, 0
			width, height = int32(sw), int32(sh)
		}

		// Strip titlebar, borders, and maximize style for true borderless fullscreen
		fsStyle := style &^ (wsOverlappedWindow | wsMaximize)
		fsExStyle := exStyle &^ (wsExDlgModalFrame | wsExWindowEdge | wsExClientEdge | wsExStaticEdge)

		_, _, _ = procSetWindowLongPtrW.Call(c.hwnd, gwlStyle, fsStyle)
		_, _, _ = procSetWindowLongPtrW.Call(c.hwnd, gwlExStyle, fsExStyle)
		_, _, _ = procSetWindowPos.Call(
			c.hwnd,
			hwndTop,
			uintptr(left),
			uintptr(top),
			uintptr(width),
			uintptr(height),
			swpNoOwnerZOrder|swpFrameChanged|swpShowWindow,
		)

		c.isFullscreen = true
		return true, nil
	}

	// Restore original window chrome, placement, and maximized/normal state
	restoreStyle := c.prevStyle &^ wsMaximize
	_, _, _ = procSetWindowLongPtrW.Call(c.hwnd, gwlStyle, restoreStyle)
	_, _, _ = procSetWindowLongPtrW.Call(c.hwnd, gwlExStyle, c.prevExStyle)
	_, _, _ = procSetWindowPlacement.Call(c.hwnd, uintptr(unsafe.Pointer(&c.prevPlacement)))
	_, _, _ = procSetWindowPos.Call(
		c.hwnd,
		0, 0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoZOrder|swpNoOwnerZOrder|swpFrameChanged,
	)

	c.isFullscreen = false
	return false, nil
}
