package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
)

// The old 512px PNG remains a native build input only; don't embed or serve it.
//
//go:embed pwa/sw.js pwa/icons/*.svg pwa/daemon-themes.css pwa/daemon-appearance.js
var pwaAssets embed.FS

// Keep content-based build metadata for callers of the existing /version.json.
// The web UI renders its version directly and does not query this endpoint.
func appBuildID() string {
	// JSON encodes byte slices as base64, preserving arbitrary PNG bytes rather
	// than replacing non-UTF-8 bytes as it would for strings.
	parts := [][]byte{[]byte(version), []byte(homePage)}
	err := fs.WalkDir(pwaAssets, "pwa", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := pwaAssets.ReadFile(path)
		if err != nil {
			return err
		}
		parts = append(parts, []byte(path), data)
		return nil
	})
	if err != nil {
		panic(err)
	}
	encoded, err := json.Marshal(parts)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded))
}

func registerWebAssetRoutes(mux *http.ServeMux) {
	buildID := appBuildID()
	serve := func(path, contentType string, body []byte) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if r.Method != http.MethodHead {
				_, _ = w.Write(body)
			}
		})
	}

	metadata, err := json.Marshal(struct {
		Version string `json:"version"`
		BuildID string `json:"buildId"`
	}{version, buildID})
	if err != nil {
		panic(err)
	}
	serve("/version.json", "application/json; charset=utf-8", metadata)
	assets := map[string]string{
		"/sw.js":                "text/javascript; charset=utf-8",
		"/daemon-appearance.js": "text/javascript; charset=utf-8",
		"/daemon-themes.css":    "text/css; charset=utf-8",
	}
	icons, err := fs.Glob(pwaAssets, "pwa/icons/*.svg")
	if err != nil {
		panic(err)
	}
	for _, icon := range icons {
		assets[icon[len("pwa"):]] = "image/svg+xml"
	}
	for path, contentType := range assets {
		body, err := pwaAssets.ReadFile("pwa" + path)
		if err != nil {
			panic(err)
		}

		serve(path, contentType, body)
	}
}
