package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestEmbeddedServerServesAppAssets(t *testing.T) {
	baseURL, shutdown, err := startEmbeddedServer()
	if err != nil {
		t.Fatalf("startEmbeddedServer failed: %v", err)
	}
	defer shutdown()

	checks := []struct {
		path        string
		wantTypeSub string
		wantBodySub string
	}{
		{"", "text/html", "Focus — Study Timer"},
		{"index.html", "text/html", "btn-fullscreen"},
		{"css/layout.css", "text/css", "top-bar-controls"},
		{"css/textures.css", "text/css", "webkit-touch-callout"},
		{"js/app.js", "javascript", "Solstice.ThemeEngine.init"},
		{"js/workspace.js", "javascript", "toggleFullscreen"},
		{"js/settings.js", "javascript", "Solstice.Settings"},
		{"js/i18n.js", "javascript", "zh-TW"},
		{"manifest.json", "application/json", "Focus"},
		{"icons/icon-192.png", "image/png", ""},
	}

	for _, tc := range checks {
		resp, err := http.Get(baseURL + tc.path)
		if err != nil {
			t.Fatalf("GET %s failed: %v", tc.path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200", tc.path, resp.StatusCode)
		}
		ct := resp.Header.Get("Content-Type")
		if !strings.Contains(strings.ToLower(ct), tc.wantTypeSub) {
			t.Errorf("GET %s Content-Type = %q, want substring %q", tc.path, ct, tc.wantTypeSub)
		}
		if tc.wantBodySub != "" && !strings.Contains(string(body), tc.wantBodySub) {
			t.Errorf("GET %s missing expected content %q", tc.path, tc.wantBodySub)
		}
	}
}
