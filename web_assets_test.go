package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebSettingsCurrentVersion(t *testing.T) {
	t.Setenv("APP_DATA_DIR", t.TempDir())
	original := version
	t.Cleanup(func() { version = original })
	version = `test<&"version`
	server := newServer()
	page := httptest.NewRecorder()
	server.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/?view=settings", nil))
	if page.Code != 200 || page.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("page response: %d %v", page.Code, page.Header())
	}
	body := page.Body.String()
	if !strings.Contains(body, `id="current-version">Current version: test&lt;&amp;&#34;version</h2>`) {
		t.Error("Settings must display the HTML-escaped version of this build")
	}
	for _, obsolete := range []string{`rel="manifest"`, `apple-mobile-web-app`, `apple-touch-icon`, `/pwa-updates.js`, `Check for updates`, `agentUpdateSafety`, `updateDraftRevision`, `{{APP_`} {
		if strings.Contains(body, obsolete) {
			t.Errorf("page still contains %q", obsolete)
		}
	}
	metadata := httptest.NewRecorder()
	server.ServeHTTP(metadata, httptest.NewRequest(http.MethodGet, "/version.json", nil))
	var result map[string]string
	if err := json.Unmarshal(metadata.Body.Bytes(), &result); err != nil || result["version"] != version || len(result["buildId"]) != 64 {
		t.Errorf("compatibility metadata: %v (%v)", result, err)
	}
}

func TestWebAssetRoutesAfterPWARetirement(t *testing.T) {
	t.Setenv("APP_DATA_DIR", t.TempDir())
	server := newServer()
	for _, route := range []struct {
		path, contentType, cacheControl string
		status                          int
	}{
		{"/", "text/html; charset=utf-8", "no-store", 200},
		{"/sw.js", "text/javascript; charset=utf-8", "no-cache", 200},
		{"/icons/agent.svg", "image/svg+xml", "no-cache", 200},
		{"/icons/daemon-barn-owl.svg", "image/svg+xml", "no-cache", 200},
		{"/daemon-themes.css", "text/css; charset=utf-8", "no-cache", 200},
		{"/daemon-appearance.js", "text/javascript; charset=utf-8", "no-cache", 200},
		{"/daemon-themes.json", "", "", 404},
		{"/version.json", "application/json; charset=utf-8", "no-cache", 200},
		{"/manifest.webmanifest", "", "", 404},
		{"/offline.html", "", "", 404},
		{"/pwa-updates.js", "", "", 404},
		{"/icons/apple-touch-icon.png", "", "", 404},
		{"/icons/icon-192.png", "", "", 404},
		{"/icons/icon-512.png", "", "", 404},
		{"/icons/missing.svg", "", "", 404},
		{"/api/auth/me", "", "", 401},
		{"/api/not-a-route", "", "", 404},
		{"/not-a-route", "", "", 404},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(method+" "+route.path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				server.ServeHTTP(rec, httptest.NewRequest(method, route.path, nil))
				if rec.Code != route.status {
					t.Fatalf("status = %d, want %d", rec.Code, route.status)
				}
				if route.contentType == "" {
					return
				}
				if rec.Header().Get("Content-Type") != route.contentType || rec.Header().Get("Cache-Control") != route.cacheControl || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
					t.Errorf("unexpected headers: %v", rec.Header())
				}
				if (rec.Body.Len() == 0) != (method == http.MethodHead) {
					t.Errorf("unexpected body length: %d", rec.Body.Len())
				}
				if route.path == "/sw.js" && method == http.MethodGet {
					script := rec.Body.String()
					if !strings.Contains(script, "registration.unregister()") || strings.Contains(script, "respondWith") || strings.Contains(script, "clients.claim") {
						t.Error("legacy worker URL must serve a retirement-only script")
					}
				}
			})
		}
	}
}
