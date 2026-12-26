//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	webview2 "github.com/jchv/go-webview2"
)

func getDataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "SolsticeStudy", "WebView2")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// launchBrowserFallback opens Solstice Study in Edge/Chrome standalone app window mode
// (or default browser) if Microsoft Edge WebView2 runtime is unavailable on an older PC.
func launchBrowserFallback(url string) {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
	}

	for _, bin := range candidates {
		if bin != "" {
			if _, err := os.Stat(bin); err == nil {
				cmd := exec.Command(bin, "--app="+url, "--window-size=1320,840")
				cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				if err := cmd.Start(); err == nil {
					_ = cmd.Wait()
					return
				}
			}
		}
	}

	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
	// Keep embedded server alive while user studies in browser fallback
	select {
	case <-time.After(12 * time.Hour):
	}
}

func main() {
	url, shutdown, err := startEmbeddedServer()
	if err != nil {
		os.Exit(1)
	}
	defer shutdown()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  getDataDir(),
		WindowOptions: webview2.WindowOptions{
			Title:  "Focus — Study Timer",
			Width:  1320,
			Height: 840,
			IconId: 1,
			Center: true,
		},
	})

	if w == nil {
		launchBrowserFallback(url)
		return
	}
	defer w.Destroy()

	w.SetSize(1320, 840, webview2.HintNone)

	// Bind native borderless Win32 fullscreen controls for the PC desktop app
	fsCtrl := newFullscreenController(uintptr(w.Window()))
	w.Init(`window.__SOLSTICE_DESKTOP__ = true;`)
	_ = w.Bind("solsticeDesktopSetFullscreen", fsCtrl.SetFullscreen)
	_ = w.Bind("solsticeDesktopToggleFullscreen", fsCtrl.ToggleFullscreen)
	_ = w.Bind("solsticeDesktopIsFullscreen", fsCtrl.IsFullscreen)

	w.Navigate(url)
	w.Run()
}
