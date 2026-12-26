package main

import (
	"context"
	"embed"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

//go:embed all:web
var embeddedWeb embed.FS

func init() {
	_ = mime.AddExtensionType(".js", "application/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
	_ = mime.AddExtensionType(".json", "application/json; charset=utf-8")
	_ = mime.AddExtensionType(".png", "image/png")
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

func resolveWebFileServer() (http.Handler, error) {
	// If a local web/ folder sits right next to SolsticeStudy.exe, serve it live
	// so local updates show immediately; otherwise fall back to the embedded web/ bundle.
	if exePath, err := os.Executable(); err == nil {
		localWeb := filepath.Join(filepath.Dir(exePath), "web")
		if info, statErr := os.Stat(filepath.Join(localWeb, "index.html")); statErr == nil && !info.IsDir() {
			return http.FileServer(http.Dir(localWeb)), nil
		}
	}
	sub, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		return nil, err
	}
	return http.FileServer(http.FS(sub)), nil
}

func newWebHandler() (http.Handler, error) {
	fileServer, err := resolveWebFileServer()
	if err != nil {
		return nil, err
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent stale browser/WebView cache when launching an updated .exe or local web files
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		if r.URL.Path == "/" || r.URL.Path == "" {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		} else {
			clean := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/"))
			if clean != r.URL.Path {
				r = r.Clone(r.Context())
				r.URL.Path = clean
			}
		}
		fileServer.ServeHTTP(w, r)
	}), nil
}

// startEmbeddedServer binds 127.0.0.1:18765 (consistent origin for localStorage/IndexedDB)
// and falls back to an OS-assigned localhost port if 18765 is busy.
func startEmbeddedServer() (url string, shutdown func(), err error) {
	handler, err := newWebHandler()
	if err != nil {
		return "", nil, err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:18765")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", nil, err
		}
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	url = "http://" + ln.Addr().String() + "/"
	shutdown = func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
	return url, shutdown, nil
}
