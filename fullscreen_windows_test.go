//go:build windows

package main

import (
	"testing"
	"unsafe"
)

func TestWin32FullscreenStructSizes(t *testing.T) {
	if got := unsafe.Sizeof(winRect{}); got != 16 {
		t.Fatalf("winRect size = %d, want 16", got)
	}
	if got := unsafe.Sizeof(winPoint{}); got != 8 {
		t.Fatalf("winPoint size = %d, want 8", got)
	}
	if got := unsafe.Sizeof(windowPlacement{}); got != 44 {
		t.Fatalf("windowPlacement size = %d, want 44", got)
	}
	if got := unsafe.Sizeof(monitorInfo{}); got != 40 {
		t.Fatalf("monitorInfo size = %d, want 40", got)
	}
}

func TestFullscreenControllerZeroHwndSafe(t *testing.T) {
	c := newFullscreenController(0)
	if c.IsFullscreen() {
		t.Fatal("new controller should start non-fullscreen")
	}
	if active, err := c.SetFullscreen(true); err != nil || active {
		t.Fatalf("SetFullscreen(true) on zero hwnd = (%v, %v), want (false, nil)", active, err)
	}
	if active, err := c.ToggleFullscreen(); err != nil || active {
		t.Fatalf("ToggleFullscreen() on zero hwnd = (%v, %v), want (false, nil)", active, err)
	}
}
